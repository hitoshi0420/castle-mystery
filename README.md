# castle-mystery - Castle Murder Mystery Game

A browser-based detective/mystery game set in a castle. Solve a murder by exploring rooms, interrogating suspects, and piecing together clues.

## Features
- Explore a multi-room castle environment
- Interact with characters and interrogate suspects
- Collect and examine clues
- Deduce the murderer through logical reasoning
- Browser-based UI (no installation needed)

## Tech Stack
- Go (backend server)
- HTML/CSS/JavaScript (browser frontend)
- JSON file persistence

## Project Structure
`
castle-mystery/
  main.go                     # Entry point (starts server)
  internal/
    server/                   # HTTP server & game logic
  go.mod                      # Go module definition
  castle_mystery_records.json # Game records
`

## Quick Start
`ash
go run main.go
# Or run the pre-built binary:
./castle-mystery.exe
`

Open the URL shown in terminal.

## License
MIT
