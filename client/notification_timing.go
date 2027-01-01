package client

// NotificationTiming holds the desktop renderer's per-account timing switches.
// Configured distinguishes an explicit zero interval from a pre-existing
// session with no notification settings. The custom popup has its own timer.
type NotificationTiming struct {
	Configured         bool `json:"configured,omitempty"`
	UseOSVersion       bool `json:"use_os_version,omitempty"`
	MinSoundIntervalMS int  `json:"min_sound_interval_ms"`
	CloseAfterMS       int  `json:"close_after_ms"`
}

// Chromium and the desktop shell both use signed 32-bit millisecond timers.
const maxNotificationDelayMS = 1<<31 - 1

func (s NotificationTiming) normalized() NotificationTiming {
	if !s.Configured || s.MinSoundIntervalMS < 0 || s.MinSoundIntervalMS > maxNotificationDelayMS {
		s.MinSoundIntervalMS = 5000
	}
	if !s.Configured || s.CloseAfterMS < 0 || s.CloseAfterMS > maxNotificationDelayMS {
		s.CloseAfterMS = 4500
	}
	return s
}

func (s *NotificationTiming) merge(raw map[string]any) {
	next := s.normalized()
	changed := false
	if on, ok := raw["enable_improve_by_window_version"].(bool); ok {
		next.UseOSVersion, changed = on, true
	}
	update := func(key string, dst *int) {
		value := raw[key]
		// The renderer's validator accepts numbers, not string coercions.
		if _, isString := value.(string); isString {
			return
		}
		if n, ok := serverConfigInt(value, 0, maxNotificationDelayMS); ok {
			*dst, changed = n, true
		}
	}
	update("min_sound_interval_per_user", &next.MinSoundIntervalMS)
	update("time_out_to_close_noti_window", &next.CloseAfterMS)
	if changed {
		next.Configured = true
		*s = next
	}
}

// NotificationTiming applies the native PC defaults even for legacy sessions.
func (c *Client) NotificationTiming() NotificationTiming {
	return c.ChatDisplayConfig().NotificationTiming.normalized()
}
