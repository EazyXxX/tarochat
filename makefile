BINARY_NAME=tarochat

.DEFAULT_GOAL := all

all: build start

build: 
	go build -o ${BINARY_NAME} .

start: 
	./${BINARY_NAME}
