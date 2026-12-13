package iterm2_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	iterm2 "github.com/taumatix/iterm2-go"
	"github.com/taumatix/iterm2-go/apipb"
)

var gitBranch = iterm2.StatusBarComponent{
	RPC: iterm2.RPC{
		Name:      "branch",
		Arguments: []string{"path"},
		Defaults:  map[string]string{"path": "session.path"},
		Handler: func(context.Context, map[string]json.RawMessage) (any, error) {
			return "main", nil
		},
	},
	ShortDescription:    "Git branch",
	DetailedDescription: "The branch of the repository the session is in.",
	Exemplar:            "main",
	UpdateCadence:       30 * time.Second,
	Identifier:          "com.example.git-branch",
}

func TestRegisterStatusBarComponentSendsTheRoleAndItsAttributes(t *testing.T) {
	host := newRPCHost()
	conn := connect(t, startFake(t, host.option()))

	reg, err := conn.RegisterStatusBarComponent(testContext(t), gitBranch)
	require.NoError(t, err)
	defer reg.Unregister(testContext(t))

	got := host.registered()
	require.Len(t, got, 1)
	assert.Equal(t, "branch", got[0].GetName())
	assert.Equal(t, apipb.RPCRegistrationRequest_STATUS_BAR_COMPONENT, got[0].GetRole())
	attrs := got[0].GetStatusBarComponentAttributes()
	require.NotNil(t, attrs)
	assert.Equal(t, "Git branch", attrs.GetShortDescription())
	assert.Equal(t, "The branch of the repository the session is in.", attrs.GetDetailedDescription())
	assert.Equal(t, "main", attrs.GetExemplar())
	assert.InDelta(t, 30.0, attrs.GetUpdateCadence(), 0.001, "sent as seconds, which is an assumption")
	assert.Equal(t, "com.example.git-branch", attrs.GetUniqueIdentifier())
	assert.Empty(t, attrs.GetKnobs(), "knobs are not typed yet")
}

func TestStatusBarComponentLeavesOutWhatWasNotSet(t *testing.T) {
	host := newRPCHost()
	conn := connect(t, startFake(t, host.option()))
	minimal := gitBranch
	minimal.DetailedDescription, minimal.Exemplar, minimal.UpdateCadence = "", "", 0

	reg, err := conn.RegisterStatusBarComponent(testContext(t), minimal)
	require.NoError(t, err)
	defer reg.Unregister(testContext(t))

	attrs := host.registered()[0].GetStatusBarComponentAttributes()
	assert.Nil(t, attrs.DetailedDescription)
	assert.Nil(t, attrs.Exemplar)
	assert.Nil(t, attrs.UpdateCadence, "no cadence asked for: iTerm2's own")
}

func TestARedrawOfAStatusBarComponentCallsItsFunction(t *testing.T) {
	host := newRPCHost()
	srv := startFake(t, host.option())
	conn := connect(t, srv)
	called := make(chan string, 1)
	c := gitBranch
	c.Handler = func(_ context.Context, args map[string]json.RawMessage) (any, error) {
		var path string
		_ = json.Unmarshal(args["path"], &path)
		called <- path
		return "dev", nil
	}
	reg, err := conn.RegisterStatusBarComponent(testContext(t), c)
	require.NoError(t, err)
	defer reg.Unregister(testContext(t))

	require.NoError(t, srv.Notify(testContext(t), call("s-1", "branch", map[string]string{"path": `"/srv/app"`})))

	assert.Equal(t, "/srv/app", <-called)
	assert.Equal(t, "s-1", host.result(t).GetRequestId())
}

func TestRegisterStatusBarComponentRefusesOneWithoutItsAttributes(t *testing.T) {
	host := newRPCHost()
	conn := connect(t, startFake(t, host.option()))
	noDescription := gitBranch
	noDescription.ShortDescription = ""
	noID := gitBranch
	noID.Identifier = ""
	negative := gitBranch
	negative.UpdateCadence = -time.Second

	for _, c := range []iterm2.StatusBarComponent{noDescription, noID, negative} {
		_, err := conn.RegisterStatusBarComponent(testContext(t), c)
		var api *iterm2.APIError
		assert.ErrorAs(t, err, &api)
	}
	assert.Empty(t, host.registered())
}

func TestAPersistentStatusBarComponentIsRegisteredAgainOnReconnect(t *testing.T) {
	host := newRPCHost()
	srv := startFake(t, host.option())
	p := connectPersistent(t, srv)

	reg, err := p.RegisterStatusBarComponent(testContext(t), gitBranch)
	require.NoError(t, err)
	defer reg.Unregister(testContext(t))
	require.Len(t, host.registered(), 1)

	srv.CloseConnections()
	nextReconnect(t, p)

	got := host.registered()
	require.Len(t, got, 2, "registered again on the new connection")
	assert.Equal(t, apipb.RPCRegistrationRequest_STATUS_BAR_COMPONENT, got[1].GetRole())
}

func TestStatusBarKnobsAreSentWithTheirTypeAndDefault(t *testing.T) {
	host := newRPCHost()
	conn := connect(t, startFake(t, host.option()))
	c := gitBranch
	c.Knobs = []iterm2.StatusBarKnob{
		{Name: "Show remote", Key: "remote", Type: iterm2.KnobCheckbox, Default: true},
		{Name: "Prefix", Key: "prefix", Type: iterm2.KnobString, Placeholder: "git:", Default: "br "},
		{Name: "Width", Key: "width", Type: iterm2.KnobPositiveFloat, Default: 12.5},
		{Name: "Colour", Key: "colour", Type: iterm2.KnobColor},
	}

	reg, err := conn.RegisterStatusBarComponent(testContext(t), c)
	require.NoError(t, err)
	defer reg.Unregister(testContext(t))

	knobs := host.registered()[0].GetStatusBarComponentAttributes().GetKnobs()
	require.Len(t, knobs, 4)
	assert.Equal(t, apipb.RPCRegistrationRequest_StatusBarComponentAttributes_Knob_Checkbox, knobs[0].GetType())
	assert.Equal(t, "remote", knobs[0].GetKey())
	assert.Equal(t, "Show remote", knobs[0].GetName())
	assert.Equal(t, "true", knobs[0].GetJsonDefaultValue())
	assert.Equal(t, apipb.RPCRegistrationRequest_StatusBarComponentAttributes_Knob_String, knobs[1].GetType())
	assert.Equal(t, "git:", knobs[1].GetPlaceholder())
	assert.Equal(t, `"br "`, knobs[1].GetJsonDefaultValue())
	assert.Equal(t, apipb.RPCRegistrationRequest_StatusBarComponentAttributes_Knob_PositiveFloatingPoint, knobs[2].GetType())
	assert.Equal(t, "12.5", knobs[2].GetJsonDefaultValue())
	assert.Equal(t, apipb.RPCRegistrationRequest_StatusBarComponentAttributes_Knob_Color, knobs[3].GetType())
	assert.Nil(t, knobs[3].JsonDefaultValue, "no default given: none sent")
}

func TestStatusBarKnobsNeedAKeyAndAKnownType(t *testing.T) {
	host := newRPCHost()
	conn := connect(t, startFake(t, host.option()))
	for _, knob := range []iterm2.StatusBarKnob{
		{Name: "x", Type: iterm2.KnobCheckbox},
		{Name: "x", Key: "k"},
		{Name: "x", Key: "k", Type: iterm2.KnobType(99)},
		{Name: "x", Key: "k", Type: iterm2.KnobString, Default: make(chan int)},
	} {
		c := gitBranch
		c.Knobs = []iterm2.StatusBarKnob{knob}
		_, err := conn.RegisterStatusBarComponent(testContext(t), c)
		assert.Error(t, err, "%+v", knob)
	}
	assert.Empty(t, host.registered(), "nothing was sent")
}

func TestStatusBarIconsAndHTMLFormatAreSent(t *testing.T) {
	host := newRPCHost()
	conn := connect(t, startFake(t, host.option()))
	c := gitBranch
	c.Icons = []iterm2.StatusBarIcon{{Data: []byte{1, 2, 3}, Scale: 1}, {Data: []byte{4, 5}, Scale: 2}}
	c.HTML = true

	reg, err := conn.RegisterStatusBarComponent(testContext(t), c)
	require.NoError(t, err)
	defer reg.Unregister(testContext(t))

	attrs := host.registered()[0].GetStatusBarComponentAttributes()
	require.Len(t, attrs.GetIcons(), 2)
	assert.Equal(t, []byte{1, 2, 3}, attrs.GetIcons()[0].GetData())
	assert.InDelta(t, 1.0, attrs.GetIcons()[0].GetScale(), 0.001)
	assert.InDelta(t, 2.0, attrs.GetIcons()[1].GetScale(), 0.001)
	assert.Equal(t, apipb.RPCRegistrationRequest_StatusBarComponentAttributes_HTML, attrs.GetFormat())
}

func TestStatusBarWithoutIconsOrHTMLSendsNeither(t *testing.T) {
	host := newRPCHost()
	conn := connect(t, startFake(t, host.option()))

	reg, err := conn.RegisterStatusBarComponent(testContext(t), gitBranch)
	require.NoError(t, err)
	defer reg.Unregister(testContext(t))

	attrs := host.registered()[0].GetStatusBarComponentAttributes()
	assert.Empty(t, attrs.GetIcons())
	assert.Nil(t, attrs.Format, "plain text is iTerm2's default, so nothing is sent")
}

func TestStatusBarIconsNeedDataAndAPositiveScale(t *testing.T) {
	host := newRPCHost()
	conn := connect(t, startFake(t, host.option()))
	for _, icon := range []iterm2.StatusBarIcon{{Scale: 1}, {Data: []byte{1}}, {Data: []byte{1}, Scale: -1}} {
		c := gitBranch
		c.Icons = []iterm2.StatusBarIcon{icon}
		_, err := conn.RegisterStatusBarComponent(testContext(t), c)
		assert.Error(t, err, "%+v", icon)
	}
	assert.Empty(t, host.registered(), "nothing was sent")
}
