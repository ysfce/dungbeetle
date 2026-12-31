package core

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/zerodha/dungbeetle/v2/models"
)

func TestMakeJobRetries(t *testing.T) {
	co := &Core{tasks: Tasks{"test": {Name: "test", Queue: "queue"}}}

	for _, n := range []int{0, 3, math.MaxInt32} {
		job, err := co.makeJob(models.JobReq{Retries: n}, "test")
		assert.NoError(t, err)
		assert.Equal(t, uint32(n), job.Opts.MaxRetries)
	}

	// Values that would wrap around in the queue's uint32.
	tooMany := int64(math.MaxUint32) + 1
	for _, n := range []int{-1, math.MinInt32, int(tooMany)} {
		if int64(n) == 0 {
			continue // int is 32 bits here, and can't hold tooMany.
		}

		_, err := co.makeJob(models.JobReq{Retries: n}, "test")
		assert.ErrorContains(t, err, "invalid `retries`", "retries = %d", n)
	}
}
