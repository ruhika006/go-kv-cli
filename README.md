# Key-Value Store (Go CLI + Server)

A simple client-server key-value store implemented in Go.  
The server keeps a map in memory (made persistent), and clients interact with it over HTTP using a CLI interface.

---

## Features

- Store and retrieve string key-value pairs.
- Remote access via HTTP.
- Simple CLI for `set` and `get` operations.
- Easy to build and run using `make`.

---

## Build & Run

### Server

```bash
make build-server   # Compile the server
make run-server     # Start the server
```

### Client

```bash
make build-client   # Compile the client
```

### Using the Client

#### Store a key-value pair

```bash
./client/client localhost:8080 set age 24
```

#### Retrieve a value

```bash
./client/client localhost:8080 get age
```

### Clean up.

```
make clean   # Removes server and client binaries
```

