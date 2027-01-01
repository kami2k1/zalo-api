package client

import "math"

const maxPhotoOCRValue = min(1<<53-1, math.MaxInt)

// PhotoOCRConfig controls on-device recognition for the desktop image viewer.
// The screenshot tool has a separate switch. A configured zero pixel limit
// means that the server does not request downscaling.
type PhotoOCRConfig struct {
	Configured   bool `json:"configured,omitempty"`
	Enabled      bool `json:"is_enabled,omitempty"`
	MaxPixels    int  `json:"max_pixel_size"`
	CacheEntries int  `json:"max_session_cache_entries"`
	CopySelected bool `json:"context_menu_copy_selected,omitempty"`
}

func (v PhotoOCRConfig) normalized() PhotoOCRConfig {
	if !v.Configured {
		return PhotoOCRConfig{MaxPixels: 1280, CacheEntries: 50}
	}
	if v.MaxPixels < 0 || v.MaxPixels > maxPhotoOCRValue {
		v.MaxPixels = 1280
	}
	if v.CacheEntries < 1 || v.CacheEntries > maxPhotoOCRValue {
		v.CacheEntries = 50
	}
	return v
}

func (v *PhotoOCRConfig) merge(fields map[string]any) {
	next := v.normalized()
	if b, ok := fields["is_enabled"].(bool); ok {
		next.Enabled = b
		next.Configured = true
	}
	if b, ok := fields["context_menu_copy_selected"].(bool); ok {
		next.CopySelected = b
		next.Configured = true
	}
	for _, f := range []struct {
		key string
		min int
		dst *int
	}{
		{"max_pixel_size", 0, &next.MaxPixels},
		{"max_session_cache_entries", 1, &next.CacheEntries},
	} {
		raw := fields[f.key]
		// PC's remote schema accepts numbers and booleans without coercion.
		if _, str := raw.(string); str {
			continue
		}
		if n, ok := serverConfigInt(raw, f.min, maxPhotoOCRValue); ok {
			*f.dst = n
			next.Configured = true
		}
	}
	if next.Configured {
		*v = next
	}
}

// PhotoOCRConfig returns the effective viewer policy for the current account.
func (c *Client) PhotoOCRConfig() PhotoOCRConfig {
	return c.ChatDisplayConfig().PhotoOCR.normalized()
}
