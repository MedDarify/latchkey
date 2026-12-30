package answers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"latchkey/internal/contract"
)

func TestTo(t *testing.T) {
	h := contract.Home{Perks: []string{"PARKING"}, Facts: contract.Facts{Wifi: 80, Noise: 28, Steps: 12}, Policy: "FIRM"}
	assert.Equal(t, "The wifi was measured at 80 Mbps, enough for video calls.", To("How fast is the WiFi?", h))
	assert.Equal(t, "Yes, you can park at the home. There is no pool.", To("Is there a pool and can I park my car?", h))
	assert.Contains(t, To("Is it quiet at night?", h), "28 dB")
	assert.Contains(t, To("How many stairs?", h), "12 steps")
	assert.Contains(t, To("Can I cancel?", h), "14 days")
	assert.Empty(t, To("Can we meet your grandmother?", h), "only the host knows")
	assert.Empty(t, To("A careful scarcely dogmatic remark", h), "words inside words do not count")
	assert.Empty(t, To("Is it noisy?", contract.Home{}), "nobody measured it")
}
