Run the server


bashgo run ./cmd/server


Send orders (in a separate terminal)


bashgo run ./cmd/loadgen -n 1000000 -clients 8


Run tests


bashgo test ./... -v