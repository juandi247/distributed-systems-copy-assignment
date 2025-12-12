FROM golang:1.24

WORKDIR /app

COPY go.mod go.sum ./
COPY *.go ./
COPY odyssey.txt ./


RUN go mod download


RUN CGO_ENABLED=0 GOOS=linux go build -o /worker-img

# Please keep this line (You can change the value, of course). The grading system will use it to set the number of worker replicas. You can use it to tell the workers how many of them are there
ENV WORKER_NUMBER=2
 
CMD ["/worker-img"]