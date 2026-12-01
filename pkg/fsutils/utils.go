package fsutils

import (
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// Decoder decodes
type Decoder interface {
	Decode(o interface{}) error
}

// jsonDecoder retains the public Decoder interface and one-value stream behavior.
// Stage framing separately so syntax failures do not partially mutate the target.
type jsonDecoder struct{ decoder *jsontext.Decoder }

func (d jsonDecoder) Decode(target interface{}) error {
	var raw jsonv1.RawMessage
	options := jsonv1.DefaultOptionsV1()
	if err := jsonv2.UnmarshalDecode(d.decoder, &raw, options); err != nil {
		// Match Decoder.Decode after the legacy error conversion, including EOF identity.
		if err.Error() == "unexpected end of JSON input" {
			return io.ErrUnexpectedEOF
		}
		return err
	}
	return jsonv2.Unmarshal(raw, target, options)
}

func ReadJSONFile(filePath string, required bool, o interface{}) (err error) {
	jsonDecoderFactory := func(r io.Reader) Decoder {
		options := jsonv1.DefaultOptionsV1()
		decoder := jsontext.NewDecoder(r, options)
		return jsonDecoder{decoder: decoder}
	}
	return ReadFile(filePath, required, o, jsonDecoderFactory)
}

func WriteJSONFile(filePath string, o interface{}) (err error) {
	var file *os.File
	file, err = os.Create(filePath)
	if err != nil {
		return
	}
	defer func() {
		if file != nil {
			_ = file.Close()
		}
	}()
	options := jsonv1.DefaultOptionsV1()
	indent := jsontext.WithIndent("\t")
	data, err := jsonv2.Marshal(o, options, indent)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	_, err = file.Write(data)
	return err
}

func ReadFile(filePath string, required bool, o interface{}, newDecoder func(r io.Reader) Decoder) (err error) {
	var file *os.File
	if file, err = os.Open(filePath); err != nil {
		if os.IsNotExist(err) && !required {
			err = nil
		}
		return err
	}
	defer func() {
		if err := file.Close(); err != nil {
			log.Printf("failed to close file %v: %v", filePath, err)
		}
	}()
	decoder := newDecoder(file)
	if err = decoder.Decode(o); err != nil {
		return err
	}
	return err
}

func DirExists(path string) (bool, error) {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err // some other error
	}
	return info.IsDir(), nil
}

// ExpandHome expands leading ~ to the user's home directory.
func ExpandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			if p == "~" {
				return home
			}
			trimmed := strings.TrimPrefix(p, "~/")
			p = filepath.Join(home, trimmed)
			p = strings.TrimSuffix(p, "/")
			return p
		}
	}
	return p
}
