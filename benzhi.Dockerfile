FROM golang:1.23.12-bookworm

ENV GOTOOLCHAIN=local
ENV CGO_ENABLED=0
ENV PATH="/usr/local/go/bin:${PATH}"

WORKDIR /workspace
COPY go.mod ./
RUN go mod download
COPY . .

RUN go test ./... -count=1
RUN go vet ./...
RUN go build ./...

CMD ["go", "test", "./...", "-count=1"]
