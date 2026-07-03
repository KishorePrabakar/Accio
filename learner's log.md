# Learner's Log

This file acts as a journal/log of "aha" moments, short learnings, and doubts.

## Build progress

1. Created the project structure:

        - social-api/
            - cmd/
                - api/
                - main.go
            - internal/
                - store/
                - storage.go
                - config/
                - config.go
            - go.mod
            - go.sum

2. Created a simple TCP server:
        
    1. **Listener Setup** (`net.Listen("tcp", ":8080")`):
        - Opens a TCP socket on port 8080
        - If error, call `log.Fatalf()` which logs and exits the program
        - `defer listener.Close()` ensures cleanup

    2. **Connection Loop** (infinite `for` loop):
        - `listener.Accept()` blocks until a client connects
        - Returns a connection object (`net.Conn`)
        - If error, log it and continue to next iteration (non-fatal)
        - Successful connection is passed to a goroutine: `go handleConnection(conn)`

    3. **Goroutine Handler** (`handleConnection(conn)`):
        - `defer conn.Close()` ensures connection cleanup
        - `bufio.NewReader(conn)` creates a buffered reader
        - Loop: `reader.ReadString('\n')` reads each line from client
        - Print received message to console and echo back to client via `conn.Write()`
        - On error (client disconnect), log and break loop

## Doubts

1. Why use `go` instead of Node.js or Python?

   - Go is a compiled language, giving it faster execution speeds than Python.
   - Go is statically typed, catching type mismatches at compile time.
   - Special features:
     - Concurrency: managing multiple tasks by interleaving execution.
     - Goroutines: lightweight threads managed by the Go runtime.
2. Project Structure:
    - `cmd\api` - Acts as the main entry point for the api. `main.go` file is present here.
    - `internal\store` - Name is internal so that it is not shared with public projects. The store subfolder contains storage layers, domain models, database adapters.
    - `internal\config` - This subfolder contains all the environment variables and config files
    - Why don't we have just a single `main.go` file?
        - Having a single main.go files for the complete project will have thousands of lines of code which is difficult to debug.
        - Having such a project structure will make refactring processes easier.