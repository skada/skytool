FROM golang:latest

WORKDIR /app

# .kube directory will be mounted at runtime
# Usage: docker run -v ~/.kube:/root/.kube skytool
RUN mkdir -p /root/.kube
COPY .kube /root/.kube
COPY .minikube /root/.minikube

# Effectively tracks changes within your go.mod file
COPY go.mod .

RUN go mod download

# Copies your source code into the app directory
COPY *.go .

RUN go mod tidy

RUN go build -o /skytool

EXPOSE 8080

ENTRYPOINT [ "/skytool" ]