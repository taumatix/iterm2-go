package iterm2

import (
	"context"
	"errors"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// ColorSetting is one colour of a colour preset, as iTerm2 reports it. Key names the setting and ColorSpace the space
// the components are in; api.proto gives neither a list of values, and the components' range is not stated.
type ColorSetting struct {
	Key                     string
	Red, Green, Blue, Alpha float32
	ColorSpace              string
}

// ColorPresets lists the names of iTerm2's colour presets.
func (c api) ColorPresets(ctx context.Context) ([]string, error) {
	resp, err := c.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_ColorPresetRequest{ColorPresetRequest: &apipb.ColorPresetRequest{
			Request: &apipb.ColorPresetRequest_ListPresets_{ListPresets: &apipb.ColorPresetRequest_ListPresets{}},
		}},
	})
	if err != nil {
		return nil, err
	}
	body := resp.GetColorPresetResponse()
	if err := checkStatus("Conn.ColorPresets", body.GetStatus()); err != nil {
		return nil, err
	}
	return body.GetListPresets().GetName(), nil
}

// ColorPreset returns the colours of the named preset. An unknown name is a *StatusError with status
// PRESET_NOT_FOUND.
func (c api) ColorPreset(ctx context.Context, name string) ([]ColorSetting, error) {
	if name == "" {
		return nil, errors.New("iterm2: a colour preset needs a name")
	}
	resp, err := c.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_ColorPresetRequest{ColorPresetRequest: &apipb.ColorPresetRequest{
			Request: &apipb.ColorPresetRequest_GetPreset_{GetPreset: &apipb.ColorPresetRequest_GetPreset{Name: proto.String(name)}},
		}},
	})
	if err != nil {
		return nil, err
	}
	body := resp.GetColorPresetResponse()
	if err := checkStatus("Conn.ColorPreset", body.GetStatus()); err != nil {
		return nil, err
	}
	var out []ColorSetting
	for _, s := range body.GetGetPreset().GetColorSettings() {
		out = append(out, ColorSetting{
			Key: s.GetKey(), Red: s.GetRed(), Green: s.GetGreen(), Blue: s.GetBlue(), Alpha: s.GetAlpha(),
			ColorSpace: s.GetColorSpace(),
		})
	}
	return out, nil
}
