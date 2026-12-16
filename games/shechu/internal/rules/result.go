package rules

import (
	"encoding/json"
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
)

// Result is how a match ended, as JSON in the record (architecture 4.14).
type Result = sim.Result

// DecodeResult reads a result the match's Over returned.
func DecodeResult(b []byte) (Result, error) {
	var r Result
	if err := json.Unmarshal(b, &r); err != nil {
		return Result{}, fmt.Errorf("shechu: result: %w", err)
	}
	return r, nil
}
