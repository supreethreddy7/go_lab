package collab

// Placeholder for CRDT/OT message structs
// Extend later with operation-based conflict resolution

type Message struct {
    User    string `json:"user"`
    Content string `json:"content"`
}
