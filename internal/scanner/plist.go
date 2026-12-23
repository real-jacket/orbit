package scanner

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
)

// parsePlistFile reads the string values of an Info.plist. XML plists are read
// directly; binary plists (which most Apple apps ship) are converted with
// plutil first, because a binary plist is otherwise unreadable and made the
// uninstall list report bundle ids like "local.app.GarageBand" for an app whose
// real identifier is com.apple.garageband10.
func parsePlistFile(path string) (map[string]string, error) {
	values, err := parsePlistArraysFile(path)
	return firstPlistStrings(values), err
}

func parsePlistArraysFile(path string) (map[string][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		recordReadError(path, err)
		return nil, err
	}
	if props := parsePlistArrays(data); len(props) > 0 {
		return props, nil
	}
	if !isBinaryPlist(data) {
		trimmed := bytes.TrimSpace(data)
		if bytes.HasPrefix(trimmed, []byte("<?xml")) || bytes.HasPrefix(trimmed, []byte("<plist")) {
			if cleaned, changed := replaceIllegalXMLControlBytes(data); changed {
				if props := parsePlistArrays(cleaned); len(props) > 0 {
					return props, nil
				}
			}
		}
		return nil, errors.New("plist has no string properties")
	}
	converted, err := convertPlistToXML(path)
	if err != nil {
		return nil, err
	}
	props := parsePlistArrays(converted)
	if len(props) == 0 {
		if cleaned, changed := replaceIllegalXMLControlBytes(converted); changed {
			props = parsePlistArrays(cleaned)
		}
	}
	if len(props) == 0 {
		return nil, errors.New("plist has no string properties")
	}
	return props, nil
}

func replaceIllegalXMLControlBytes(data []byte) ([]byte, bool) {
	if bytes.IndexByte(data, 0) >= 0 {
		return nil, false
	}
	count := 0
	for _, b := range data {
		if b < 0x20 && b != '\t' && b != '\n' && b != '\r' {
			count++
		}
	}
	if count == 0 {
		return nil, false
	}
	cleaned := make([]byte, 0, len(data)+2*count)
	for _, b := range data {
		if b < 0x20 && b != '\t' && b != '\n' && b != '\r' {
			// Replacing instead of deleting keeps metadata identifiers from joining.
			cleaned = append(cleaned, "\ufffd"...)
		} else {
			cleaned = append(cleaned, b)
		}
	}
	return cleaned, true
}

// isBinaryPlist reports whether data starts with the binary plist magic.
func isBinaryPlist(data []byte) bool {
	return bytes.HasPrefix(bytes.TrimSpace(data), []byte("bplist00"))
}

// convertPlistToXML asks plutil for an XML copy of a binary plist on stdout.
func convertPlistToXML(path string) ([]byte, error) {
	cmd := exec.Command("/usr/bin/plutil", "-convert", "xml1", "-o", "-", "--", path)
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return output, nil
}

// parsePlist reads the string values of an Info.plist. The app only needs the
// bundle's name, identifier and version, so this reads the XML plist that app
// bundles ship and ignores everything else. A binary plist yields nothing;
// parsePlistFile converts those first.
func parsePlist(data []byte) map[string]string {
	return firstPlistStrings(parsePlistArrays(data))
}

func firstPlistStrings(values map[string][]string) map[string]string {
	props := make(map[string]string, len(values))
	for key, strings := range values {
		if len(strings) > 0 {
			props[key] = strings[0]
		}
	}
	return props
}

// Keep complete top-level string arrays; nested dictionaries do not own app metadata.
func parsePlistArrays(data []byte) map[string][]string {
	props := map[string][]string{}
	if !bytes.HasPrefix(bytes.TrimSpace(data), []byte("<?xml")) &&
		!bytes.HasPrefix(bytes.TrimSpace(data), []byte("<plist")) {
		return nil
	}
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var key, capture string
	var stack []string
	var text strings.Builder
	seenRoot, seenDict := false, false
	seenKeys := map[string]bool{}
	for {
		token, err := decoder.Token()
		if err != nil {
			if err != io.EOF {
				return nil
			}
			break
		}
		switch element := token.(type) {
		case xml.StartElement:
			name, depth := element.Name.Local, len(stack)
			if key == "com.apple.security.application-groups" && (depth == 2 && name != "array" || depth == 3 && name != "string") {
				return nil
			}
			if capture != "" {
				return nil
			}
			if depth == 0 {
				if seenRoot || name != "plist" {
					return nil
				}
				seenRoot = true
			}
			if depth == 1 {
				if seenDict || name != "dict" {
					return nil
				}
				seenDict = true
			}
			if depth == 2 && name == "key" {
				if key != "" {
					return nil
				}
				capture = "key"
				text.Reset()
			} else if name == "string" && key != "" && (depth == 2 || depth == 3 && stack[2] == "array") {
				capture = "string"
				text.Reset()
			}
			if depth == 2 && name != "key" && key == "" {
				return nil
			}
			stack = append(stack, name)
		case xml.CharData:
			if capture != "" {
				text.Write(element)
			} else if len(stack) == 0 && len(bytes.TrimSpace(element)) > 0 {
				return nil
			}
		case xml.EndElement:
			if capture == "key" {
				key = strings.TrimSpace(text.String())
				if key == "" || seenKeys[key] {
					return nil
				}
				seenKeys[key] = true
			} else if capture == "string" {
				props[key] = append(props[key], text.String())
			}
			capture = ""
			if len(stack) == 3 && element.Name.Local != "key" {
				key = ""
			}
			stack = stack[:len(stack)-1]
		}
	}
	if !seenDict || len(stack) != 0 || key != "" {
		return nil
	}
	return props
}
