package snowflake

import (
	"fmt"
	"testing"
)

func TestIDConstructor(t *testing.T) {
	t.Run("should new id constructor with correct mask and max", func(t *testing.T) {
		type testCase struct {
			IsError       bool
			NodeBits      uint8
			StepBits      uint8
			TimestampMask int64
			NodeMask      int64
			StepMask      int64
			TimestampMax  int64
			NodeMax       int64
			StepMax       int64
		}

		testCases := []testCase{
			{
				IsError:       false,
				NodeBits:      10,
				StepBits:      12,
				TimestampMask: int64(uint64(1<<63) - (1 << 22)),
				NodeMask:      int64(1<<22) - (1 << 12),
				StepMask:      int64(1<<12) - 1,
				TimestampMax:  (1 << 41) - 1,
				NodeMax:       (1 << 10) - 1,
				StepMax:       (1 << 12) - 1,
			},
		}

		for _, tc := range testCases {
			newIDConst, err := NewIDConstructor(tc.NodeBits, tc.StepBits)

			if tc.IsError {
				AssertError(t, err)
				continue
			}
			AssertNoError(t, err)

			AssertEqual(t, newIDConst.timestampMask, tc.TimestampMask)
			AssertEqual(t, newIDConst.nodeMask, tc.NodeMask)
			AssertEqual(t, newIDConst.stepMask, tc.StepMask)
			AssertEqual(t, newIDConst.timestampMax, tc.TimestampMax)
			AssertEqual(t, newIDConst.nodeMax, tc.NodeMax)
			AssertEqual(t, newIDConst.stepMax, tc.StepMax)
		}
	})

	t.Run("GenID should create correct snowflakeID base on given timestamp, nodeID, stepCnt", func(t *testing.T) {
		type testCase struct {
			IsError   bool
			Timestamp int64
			NodeID    int64
			StepCnt   int64
			ID        SID
		}

		testCases := []testCase{
			{
				IsError:   true,
				Timestamp: -1,
				NodeID:    1,
				StepCnt:   1,
			},
			{
				IsError:   true,
				Timestamp: 1 << defaultTimestampBits,
				NodeID:    1,
				StepCnt:   1,
			},
			{
				IsError:   true,
				Timestamp: 1,
				NodeID:    -1,
				StepCnt:   1,
			},
			{
				IsError:   true,
				Timestamp: 1,
				NodeID:    1 << defaultNodeBits,
				StepCnt:   1,
			},
			{
				IsError:   true,
				Timestamp: 1,
				NodeID:    1,
				StepCnt:   -1,
			},
			{
				IsError:   true,
				Timestamp: 1,
				NodeID:    1,
				StepCnt:   1 << defaultStepBits,
			},
			{
				IsError:   false,
				Timestamp: 1,
				NodeID:    1,
				StepCnt:   1,
				ID:        (1 << 22) | (1 << 12) | 1,
			},
		}

		newIDConst, err := NewDefaultIDConstructor()

		AssertNoError(t, err)
		for _, tc := range testCases {
			t.Run(fmt.Sprintf("timestamp=%d, nodeID=%d, stepCnt=%d", tc.Timestamp, tc.NodeID, tc.StepCnt), func(t *testing.T) {

				snowflakeID, err := newIDConst.GenID(tc.Timestamp, tc.NodeID, tc.StepCnt)

				if tc.IsError {
					AssertError(t, err)
					return
				}

				AssertEqual(t, snowflakeID, tc.ID)

			})
		}
	})
}
