package xmind

// XMindFile represents the structure of an .xmind file
type XMindFile struct {
	Content  []byte
	Filename string
	Metadata Metadata
}

type Metadata struct {
	Title        string
	Author       string
	CreatedDate  string
	ModifiedDate string
}
