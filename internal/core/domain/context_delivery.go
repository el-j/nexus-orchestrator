package domain

// ContextManifestPrefix starts the task log line that lists the context files a task was given. The rest
// of the line is a JSON array of ContextDelivery, in the order of the task's contextFiles.
const ContextManifestPrefix = "context manifest: "

// How a context file reached the model.
const (
	// DeliveryFull means the whole file was sent.
	DeliveryFull = "full"
	// DeliveryOutline means only the start of the file and its declarations were sent, to fit the budget.
	DeliveryOutline = "outline"
	// DeliveryShortened means the file was cut to fit the budget.
	DeliveryShortened = "shortened"
)

// ContextDelivery says what became of one context file: the exact size and sha256 of the file as it was
// read, and how much of it the model was given. A trimmed file is still described by the whole file, so a
// client can tell whether it matches the copy it sent.
type ContextDelivery struct {
	Path     string `json:"path"`
	Bytes    int    `json:"bytes"`
	SHA256   string `json:"sha256"`
	Delivery string `json:"delivery"`
}
