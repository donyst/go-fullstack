package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/example/go-fullstack-template/internal/core"
)

func TestMemorySaveRejectsDuplicateEmail(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	m := NewMemory()

	first := core.User{ID: "u1", Email: "a@b.co", Name: "A", CreatedAt: time.Unix(100, 0)}
	if err := m.Save(ctx, first); err != nil {
		t.Fatalf("Save(first) err = %v", err)
	}

	// Cùng email nhưng id khác -> phải báo trùng, không được ghi đè im lặng.
	second := core.User{ID: "u2", Email: "a@b.co", Name: "B", CreatedAt: time.Unix(200, 0)}
	if err := m.Save(ctx, second); !errors.Is(err, core.ErrDuplicateEmail) {
		t.Fatalf("Save(dup) err = %v, want ErrDuplicateEmail", err)
	}

	got, err := m.Get(ctx, "u1")
	if err != nil {
		t.Fatalf("Get(u1) err = %v", err)
	}
	if got.Name != "A" {
		t.Errorf("user bị ghi đè: Name = %q, want A", got.Name)
	}
}

// Ghi lại chính id đó (update) không bị coi là trùng.
func TestMemorySaveSameIDDuplicate(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	m := NewMemory()
	u := core.User{ID: "u1", Email: "a@b.co", Name: "A", CreatedAt: time.Unix(1, 0)}
	if err := m.Save(ctx, u); err != nil {
		t.Fatal(err)
	}
	u.Name = "Renamed"
	if err := m.Save(ctx, u); err != nil {
		t.Fatalf("Save(update) err = %v, want nil", err)
	}
}

// List phải ổn định theo thứ tự (created_at DESC) và trả bản clone,
// vì duyệt map cho thứ tự ngẫu nhiên.
func TestMemoryListStableOrderAndPaging(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	m := NewMemory()
	seed := []core.User{
		{ID: "u1", Email: "1@b.co", CreatedAt: time.Unix(100, 0)},
		{ID: "u2", Email: "2@b.co", CreatedAt: time.Unix(300, 0)},
		{ID: "u3", Email: "3@b.co", CreatedAt: time.Unix(200, 0)},
	}
	for _, u := range seed {
		if err := m.Save(ctx, u); err != nil {
			t.Fatal(err)
		}
	}

	// Chạy 20 lần: nếu không sort thì thứ tự map sẽ đổi và test đỏ.
	for range 20 {
		all, err := m.List(ctx, 10, 0)
		if err != nil {
			t.Fatal(err)
		}
		want := []core.UserID{"u2", "u3", "u1"} // 300, 200, 100
		if len(all) != len(want) {
			t.Fatalf("len = %d, want %d", len(all), len(want))
		}
		for i, id := range want {
			if all[i].ID != id {
				t.Fatalf("order[%d] = %s, want %s (thứ tự phải ổn định)", i, all[i].ID, id)
			}
		}
	}

	page, err := m.List(ctx, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 2 || page[0].ID != "u3" || page[1].ID != "u1" {
		t.Fatalf("List(limit=2,offset=1) = %v", idsOf(page))
	}

	// offset ngoài phạm vi -> rỗng, không panic.
	tail, err := m.List(ctx, 5, 99)
	if err != nil {
		t.Fatal(err)
	}
	if len(tail) != 0 {
		t.Errorf("List(offset=99) = %v, want rỗng", idsOf(tail))
	}
}

// Sửa phần tử trả về không được ảnh hưởng state nội bộ.
func TestMemoryListReturnsCopy(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	m := NewMemory()
	if err := m.Save(ctx, core.User{ID: "u1", Email: "a@b.co", Name: "A"}); err != nil {
		t.Fatal(err)
	}

	got, err := m.List(ctx, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	got[0].Name = "BIẾN ĐỔI"

	again, err := m.Get(ctx, "u1")
	if err != nil {
		t.Fatal(err)
	}
	if again.Name != "A" {
		t.Errorf("List trả slice chia sẻ bộ nhớ: Name = %q, muốn A", again.Name)
	}
}

func idsOf(us []core.User) []core.UserID {
	out := make([]core.UserID, 0, len(us))
	for _, u := range us {
		out = append(out, u.ID)
	}
	return out
}

func BenchmarkMemoryList(b *testing.B) {
	ctx := context.Background()
	m := NewMemory()
	base := time.Unix(1_700_000_000, 0)
	for i := range 500 {
		if err := m.Save(ctx, core.User{
			ID:        core.UserID(core.NewID()),
			Email:     string(rune('a'+i%26)) + string(rune('a'+i/26)) + "@x.co",
			Name:      "n",
			CreatedAt: base.Add(time.Duration(i) * time.Second),
		}); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := m.List(ctx, 50, 0); err != nil {
			b.Fatal(err)
		}
	}
}
