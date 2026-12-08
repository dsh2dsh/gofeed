package atom

import "strings"

type textAttributes struct {
	Type string
	Mode string
}

func (self *textAttributes) XHTML() bool {
	return self.Type == "xhtml" || strings.Contains(self.Type, "/xhtml")
}

func (self *textAttributes) XML() bool {
	return self.ModeXML() || strings.HasSuffix(self.Type, "+xml") ||
		strings.HasSuffix(self.Type, "/xml")
}

func (self *textAttributes) ModeXML() bool { return self.Mode == "xml" }

func (self *textAttributes) Encoded() bool {
	if self.Mode == "base64" {
		return true
	}

	textEncoding := self.Type == "text" || self.Type == "html" ||
		strings.HasPrefix(self.Type, "text/") ||
		(self.Type == "" && self.Mode == "")
	if textEncoding {
		return false
	}

	mediaTypes := strings.HasPrefix(self.Type, "image/") ||
		strings.HasPrefix(self.Type, "audio/") ||
		strings.HasPrefix(self.Type, "video/")
	if mediaTypes {
		return true
	}

	switch self.Type {
	case "application/octet-stream", "application/pdf", "application/zip",
		"application/gzip", "application/x-gzip", "application/ogg":
		return true
	}
	return false
}

func (self *textAttributes) Escaped() bool { return self.Mode == "escaped" }
