# Build the server binary
build-server:
	cd server && go build -o server .

# Run server.
run-server: build-server
	./server/server

# Build the client binary
build-client:
	cd client && go build -o client .

# Clean up built binaries
clean:
	rm -f server/server client/client