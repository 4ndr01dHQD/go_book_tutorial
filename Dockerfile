FROM golang:1.24.4

WORKDIR /app
COPY go.mod .
ADD / /app/
ADD /api /app/api
ADD /metrics /app/metrics
RUN go mod tidy
RUN go mod download
RUN CGO_ENABLED=0 && GOOS=linux && cd /app/  && \
    go build -a -o /bin/go_book_tutorial ./
CMD /bin/go_book_tutorial