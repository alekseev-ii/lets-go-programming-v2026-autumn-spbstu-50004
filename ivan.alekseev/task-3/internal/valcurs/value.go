package valcurs

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

type Value float64

func (v *Value) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var s string
	if err := d.DecodeElement(&s, &start); err != nil {
		return err
	}

	normalized := strings.ReplaceAll(s, ",", ".")

	f, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return fmt.Errorf("error while parsing value %q: %w", normalized, err)
	}

	*v = Value(f)

	return nil
}

func (v *Value) MarshalJSON() ([]byte, error) {
	return json.Marshal(float64(*v))
}
