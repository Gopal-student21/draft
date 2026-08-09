package design

// S returns a string content value (empty when missing).
func (b *Block) S(key string) string {
	if b.Content == nil {
		return ""
	}
	if v, ok := b.Content[key].(string); ok {
		return v
	}
	return ""
}

// F returns a float content value (0 when missing).
func (b *Block) F(key string) float64 {
	if b.Content == nil {
		return 0
	}
	switch v := b.Content[key].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	}
	return 0
}

// B returns a bool content value (false when missing).
func (b *Block) B(key string) bool {
	if b.Content == nil {
		return false
	}
	if v, ok := b.Content[key].(bool); ok {
		return v
	}
	return false
}

// List returns a content slice of raw items.
func (b *Block) List(key string) []any {
	if b.Content == nil {
		return nil
	}
	if v, ok := b.Content[key].([]any); ok {
		return v
	}
	return nil
}

// Strings returns a slice of strings for a content key that holds string items.
func (b *Block) Strings(key string) []string {
	var out []string
	for _, it := range b.List(key) {
		if s, ok := it.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// MapItems returns the items of a list key as maps (for cards, tiers, faq...).
func (b *Block) MapItems(key string) []map[string]any {
	var out []map[string]any
	for _, it := range b.List(key) {
		if m, ok := it.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

// ItemS reads a string from a map item.
func ItemS(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

// ItemL reads a list from a map item.
func ItemL(m map[string]any, key string) []any {
	if m == nil {
		return nil
	}
	if v, ok := m[key].([]any); ok {
		return v
	}
	return nil
}

// ItemF reads a float from a map item.
func ItemF(m map[string]any, key string) float64 {
	if m == nil {
		return 0
	}
	switch v := m[key].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	}
	return 0
}

// ItemB reads a bool from a map item.
func ItemB(m map[string]any, key string) bool {
	if m == nil {
		return false
	}
	if v, ok := m[key].(bool); ok {
		return v
	}
	return false
}
