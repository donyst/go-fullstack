// Command namingcheck kiểm tra quy ước đặt tên và cấu trúc package của một module Go.
// Đây là "luật" chạy được: CI fail khi vi phạm, không cần ai nhớ danh sách.
//
// Dùng: go run ./checks/namingcheck [đường-dẫn-module]
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// pkgForbidden là những cái tên bọc mọi thứ lại với nhau -> sau này thành bãi rác.
var pkgForbidden = map[string]string{
	"utils":   "tách theo miền nghiệp vụ thay vì gom linh tinh",
	"common":  "không có ranh giới rõ, sẽ phình to",
	"helpers": "như utils",
	"misc":    "như utils",
	"shared":  "chia sẻ bằng package cụ thể, không gom",
	"base":    "kế thừa bằng nhúng struct, không cần package 'base'",
	"model":   "quá mơ hồ; đặt tên theo miền cụ thể (user, order)",
	"util":    "như utils",
}

var (
	// Tên package: chữ thường, không dấu gạch dưới, không viết hoa xen kẽ.
	rePkgName = regexp.MustCompile(`^[a-z][a-z0-9]*$`)
	// File test phải kết thúc bằng _test.go.
	reTestFile = regexp.MustCompile(`_test\.go$`)
	// Internal test package (xử lý nội bộ) nên dùng pkg_test để ép qua API public.
	reExternalTestPkg = regexp.MustCompile(`_test$`)
	// reGeneratedMarker theo đặc tả chính thức của Go (go.dev/s/generatedcode):
	// dòng ngay trước khai báo package, khớp `^// Code generated .* DO NOT EDIT\.$`.
	reGeneratedMarker = regexp.MustCompile(`^// Code generated [^\n]* DO NOT EDIT\.$`)
)

type violation struct {
	File string
	Line int
	Rule string
	Msg  string
}

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	if st, err := os.Stat(root); err != nil || !st.IsDir() { //nolint:gosec // G703: path vào từ CLI arg của dev tool, không từ user input
		fmt.Fprintf(os.Stderr, "không phải thư mục module: %s\n", root)
		os.Exit(2)
	}

	var vs []violation
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error { //nolint:gosec // G703: cùng lý do với os.Stat ở trên
		if err != nil {
			return err
		}
		if d.IsDir() {
			base := filepath.Base(p)
			if base == ".git" || base == "node_modules" || base == "testdata" || strings.HasPrefix(base, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, ".pb.go") || strings.Contains(p, "go_generated") {
			return nil
		}
		vs = append(vs, checkFile(root, p)...)
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "walk:", err)
		os.Exit(2)
	}

	sort.Slice(vs, func(i, j int) bool {
		if vs[i].File != vs[j].File {
			return vs[i].File < vs[j].File
		}
		return vs[i].Line < vs[j].Line
	})

	for _, v := range vs {
		fmt.Printf("%s:%d  [%s] %s\n", v.File, v.Line, v.Rule, v.Msg)
	}
	if len(vs) == 0 {
		fmt.Printf("namingcheck: OK — %s tuân thủ quy ước\n", root)
		return
	}
	fmt.Printf("\nnamingcheck: %d vi phạm\n", len(vs))
	os.Exit(1)
}

func checkFile(root, path string) []violation {
	var out []violation
	rel, err := filepath.Rel(root, path)
	if err != nil {
		rel = path
	}
	rel = filepath.ToSlash(rel)

	fset := token.NewFileSet()
	// Parse đủ để có doc comment và position.
	f, perr := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if perr != nil {
		return []violation{{File: rel, Line: 1, Rule: "parse", Msg: perr.Error()}}
	}
	// File sinh tự động được MIỄN toàn bộ kiểm tra. Bắt sửa sqlcgen/*.go là vô nghĩa:
	// lần `sqlc generate` sau sẽ ghi đè, và nó vi phạm chính điều "không sửa file
	// sinh tự động" mà repo này đặt ra cho người và AI.
	if isGenerated(f) {
		return nil
	}
	pkg := f.Name.Name
	dir := filepath.ToSlash(filepath.Dir(rel))

	// 1. Tên package hợp lệ.
	if !rePkgName.MatchString(pkg) && !reExternalTestPkg.MatchString(pkg) {
		out = append(out, violation{
			rel, fset.Position(f.Name.Pos()).Line, "pkg-name",
			fmt.Sprintf("package %q phải chữ thường liền mạch (^[a-z][a-z0-9]*$)", pkg),
		})
	}
	// 2. Tên package nằm trong danh sách cấm.
	if why, bad := pkgForbidden[pkg]; bad {
		out = append(out, violation{
			rel, fset.Position(f.Name.Pos()).Line, "pkg-forbidden",
			fmt.Sprintf("package %q: %s", pkg, why),
		})
	}
	// 3. Một thư mục một package (trừ _test ngoài).
	if !reTestFile.MatchString(path) {
		out = append(out, checkOnePkgPerDir(root, dir)...)
	}
	// 4. Package name trùng tên thư mục cha, trừ cmd/* và package main.
	base := filepath.Base(dir)
	if pkg != "main" && base != "." && !strings.EqualFold(pkg, base) && !reExternalTestPkg.MatchString(pkg) {
		out = append(out, violation{
			rel, fset.Position(f.Name.Pos()).Line, "pkg-dir-mismatch",
			fmt.Sprintf("package %q trong thư mục %q — tên package nên khớp thư mục để import predictible", pkg, dir),
		})
	}
	// 5. Tên file: snake_case chữ thường, không viết hoa.
	name := strings.TrimSuffix(filepath.Base(rel), ".go")
	if name != "main" && strings.ToLower(name) != name {
		out = append(out, violation{
			rel, 1, "file-name",
			fmt.Sprintf("file %q nên chữ thường + gạch dưới (user_repo.go, không phải UserRepo.go)", filepath.Base(rel)),
		})
	}
	// 6. Export identifier phải có doc comment bắt đầu bằng chính tên nó.
	//    File test được miễn: TestXxx/BenchmarkXxx/FuzzXxx là pattern bắt buộc của go test,
	//    ép doc cho chúng chỉ thêm nhiễu.
	if reTestFile.MatchString(path) {
		return out
	}
	for _, d := range f.Decls {
		switch decl := d.(type) {
		case *ast.FuncDecl:
			if decl.Recv != nil || !decl.Name.IsExported() {
				continue
			}
			out = append(out, needDoc(rel, fset, decl.Pos(), decl.Doc, decl.Name.Name, "func")...)
		case *ast.GenDecl:
			if decl.Tok != token.TYPE && decl.Tok != token.CONST && decl.Tok != token.VAR {
				continue
			}
			for _, spec := range decl.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if s.Name.IsExported() {
						out = append(out, needDoc(rel, fset, s.Pos(), pickDoc(s.Doc, decl.Doc), s.Name.Name, "type")...)
					}
				case *ast.ValueSpec:
					for _, n := range s.Names {
						if n.IsExported() {
							out = append(out, needDoc(rel, fset, n.Pos(), pickDoc(s.Doc, decl.Doc), n.Name, "value")...)
						}
					}
				}
			}
		}
	}
	return out
}

// isGenerated báo file mang dấu "Code generated ... DO NOT EDIT." của Go
// (đặc tả go.dev/s/generatedcode).
//
// Hai cái bẫy đã gặp thật khi viết hàm này:
//  1. Phải đọc c.Text (comment nguyên văn còn dấu //). CommentGroup.Text() đã
//     strip "//" nên regex "^// Code generated" không bao giờ khớp.
//  2. sqlc để marker ở ĐẦU file, có DÒNG TRỐNG trước `package`, nên nó KHÔNG phải
//     package doc (f.Doc == nil) mà nằm trong f.Comments. Chỉ quét f.Doc sẽ bỏ sót
//     toàn bộ file do sqlc sinh.
func isGenerated(f *ast.File) bool {
	match := func(list []*ast.Comment) bool {
		for _, c := range list {
			if reGeneratedMarker.MatchString(c.Text) {
				return true
			}
		}
		return false
	}
	if f.Doc != nil && match(f.Doc.List) {
		return true
	}
	for _, g := range f.Comments {
		if match(g.List) {
			return true
		}
	}
	return false
}

// pickDoc ưu tiên comment dính ngay trên từng spec trong block var/const/type,
// fallback sang comment của cả block.
func pickDoc(specDoc, declDoc *ast.CommentGroup) *ast.CommentGroup {
	if specDoc != nil && strings.TrimSpace(specDoc.Text()) != "" {
		return specDoc
	}
	return declDoc
}

func needDoc(rel string, fset *token.FileSet, pos token.Pos, doc *ast.CommentGroup, name, kind string) []violation {
	line := fset.Position(pos).Line
	if doc == nil {
		return []violation{{
			rel, line, "export-doc",
			fmt.Sprintf("%s %q đã export nhưng không có doc comment", kind, name),
		}}
	}
	text := strings.TrimSpace(doc.Text())
	if text == "" {
		return []violation{{rel, line, "export-doc", fmt.Sprintf("%s %q có doc rỗng", kind, name)}}
	}
	if !strings.HasPrefix(text, name) {
		return []violation{{
			rel, line, "export-doc-prefix",
			fmt.Sprintf("doc của %q nên bắt đầu bằng chính tên (Go convention), đang bắt đầu bằng %q", name, firstWord(text)),
		}}
	}
	return nil
}

func firstWord(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if i := strings.IndexByte(s, ' '); i > 0 && i < 40 {
		return s[:i]
	}
	if len(s) > 40 {
		return s[:40]
	}
	return s
}

// checkOnePkgPerDir đảm bảo thư mục không lẫn hai package khác nhau
// (ngoại lệ package foo_test).
func checkOnePkgPerDir(root, dir string) []violation {
	abs := filepath.Join(root, filepath.FromSlash(dir))
	entries, err := os.ReadDir(abs)
	if err != nil {
		return nil
	}
	names := map[string]int{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		fset := token.NewFileSet()
		f, perr := parser.ParseFile(fset, filepath.Join(abs, e.Name()), nil, 0)
		if perr != nil {
			continue
		}
		if reExternalTestPkg.MatchString(f.Name.Name) {
			continue
		}
		names[f.Name.Name]++
	}
	if len(names) > 1 {
		var list []string
		for k := range names {
			list = append(list, k)
		}
		sort.Strings(list)
		return []violation{{
			dir + "/", 1, "one-pkg-per-dir",
			fmt.Sprintf("thư mục chứa nhiều package: %s", strings.Join(list, ", ")),
		}}
	}
	return nil
}
