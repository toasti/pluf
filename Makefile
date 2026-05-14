build:
	go build -o bin/pluf main.go

tidy: 
	go mod tidy

vendor: 
	go mod vendor

PROFILE ?= "https://poeladder.com/profile?isPoe2=false&ladderIdentifier=SSF_Mirage&user=toasti123-4433&refresh=1"
run:
	go run main.go $(PROFILE)
