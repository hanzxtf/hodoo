package odoo

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// OdooString unmarshals Odoo's Char/Text/Html fields, which return false instead of null when unset.
type OdooString string

func (s *OdooString) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) || bytes.Equal(data, []byte("false")) {
		*s = ""
		return nil
	}
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	*s = OdooString(str)
	return nil
}

// Many2One unmarshals Odoo's many2one field, which is either false, an integer id, or [id, "Name"].
type Many2One struct {
	ID   int64  `json:"id"`
	Name string `json:"name,omitempty"`
	Set  bool   `json:"-"`
}

func (m *Many2One) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) || bytes.Equal(data, []byte("false")) {
		*m = Many2One{}
		return nil
	}
	if len(data) > 0 && data[0] == '[' {
		var pair []json.RawMessage
		if err := json.Unmarshal(data, &pair); err != nil {
			return err
		}
		if len(pair) < 2 {
			return fmt.Errorf("expected [id, name] tuple, got %s", string(data))
		}
		var id int64
		if err := json.Unmarshal(pair[0], &id); err != nil {
			return err
		}
		var name string
		if err := json.Unmarshal(pair[1], &name); err != nil {
			return err
		}
		*m = Many2One{ID: id, Name: name, Set: true}
		return nil
	}
	var id int64
	if err := json.Unmarshal(data, &id); err != nil {
		return err
	}
	*m = Many2One{ID: id, Set: true}
	return nil
}

func (m Many2One) MarshalJSON() ([]byte, error) {
	if !m.Set {
		return []byte("false"), nil
	}
	if m.Name != "" {
		return json.Marshal([]any{m.ID, m.Name})
	}
	return json.Marshal(m.ID)
}
