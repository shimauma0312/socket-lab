FROM golang:1.25.4

RUN apt-get update && apt-get install -y git

RUN mkdir -p /go/pkg && chmod -R 777 /go

# ホットリロードツール "Air" のインストール
# Note: Go 1.25で動く最新版に固定(v1.67.2以降はGo 1.26が必要)
RUN go install github.com/air-verse/air@v1.67.1

WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

CMD ["air", "-c", ".air.toml"]