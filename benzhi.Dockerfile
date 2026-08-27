FROM golang:1.24.6-bookworm

ENV GOTOOLCHAIN=local
WORKDIR /app

RUN apt-get update \
    && apt-get install -y --no-install-recommends nodejs npm \
    && rm -rf /var/lib/apt/lists/*

COPY go.mod ./
RUN go mod download

COPY frontend/package.json frontend/package-lock.json ./frontend/
RUN cd frontend && npm install

COPY . .
RUN cd frontend && npm run build
RUN go build ./...

CMD ["bash"]
