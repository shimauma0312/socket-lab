FROM golang:1.25.4

RUN apt-get update && apt-get install -y git

RUN mkdir -p /go/pkg && chmod -R 777 /go

# ホットリロードツール "Air" のインストール
# Note: Airの最新のリポジトリを指定してる
RUN go install github.com/air-verse/air@latest

WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

CMD ["air", "-c", ".air.toml"]