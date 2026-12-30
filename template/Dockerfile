# Multi-stage: build tĩnh, chạy trên distroless nonroot.
# Image cuối chỉ có binary + certs: không shell, không package manager.

# Ghim PATCH version: golang:1.26 là tag trôi, build hôm nay khác tuần sau.
# Dòng `toolchain` trong go.mod mới là thứ quyết định compiler dùng bản nào; image ở đây
# cần >= mức đó. Xem docs/01-nen-tang/nang-go-1.27.md.
FROM golang:1.27.5 AS build
WORKDIR /src

# Hai lớp cache: chỉ rebuild dependency khi go.mod/go.sum đổi
COPY go.mod go.sum* ./
RUN go mod download

COPY . .
# CGO_ENABLED=0 -> binary tĩnh, chạy được trên distroless static
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/api"]
