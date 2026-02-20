package gdocs

import (
	"log"
)

// Client is a stub for a Google Docs REST client. 
// Fully implementing OAuth2/JWT in a lightweight way takes more code,
// so this serves as the foundational skeleton.
type Client struct {
	credsPath string
}

func NewClient(credsPath string) *Client {
	return &Client{credsPath: credsPath}
}

// AppendText appends text to a document.
func (c *Client) AppendText(docID, text string) error {
	if c.credsPath == "" {
		log.Println("GDocs client: missing credentials path, skipping real API call.")
		return nil
	}
	
	// TODO: Construct and sign JWT, then POST to https://docs.googleapis.com/v1/documents/{documentId}:batchUpdate
	log.Printf("GDocs stub: appending %d bytes to doc %s\n", len(text), docID)
	return nil
}
