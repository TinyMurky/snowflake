// Package snowflake implement lock free
// generator that can generate snowflake
package snowflake

import (
	"fmt"
)

const (
	defaultEpoch         int64 = 1288834974657
	defaultTimestampBits uint8 = 41
	defaultNodeBits      uint8 = 10
	defaultStepBits      uint8 = 12
)

// SID implement snow flake id defined by twitter
type SID int64

// IDConstructor construct timestamp, node_id, step_cnt into snowflakeID
type IDConstructor struct {
	timestampMask int64
	nodeMask      int64
	stepMask      int64

	nodeMax      int64
	stepMax      int64
	timestampMax int64

	timestampShift uint8
	nodeShift      uint8
}

// NewDefaultIDConstructor will return a constructor wil format as:
//
//  1. 41 bits timestamp
//  2. 10 bits node_id
//  3. 12 bits step_cnt
func NewDefaultIDConstructor() (*IDConstructor, error) {
	return NewIDConstructor(defaultNodeBits, defaultStepBits)
}

// NewIDConstructor will return a constructor wil format as:
//
//  1. 41 bits timestamp
//  2. nodeBits of node_id
//  3. stepBits step_cnt
//
// nodeBits and stepBits share 22 bits
func NewIDConstructor(nodeBits, stepBits uint8) (*IDConstructor, error) {
	if nodeBits+stepBits != 22 {
		return nil, fmt.Errorf("sum of nodeBits and stepBits should be 22 bits, got nodeBits=%d, stepBits=%d", nodeBits, stepBits)
	}

	// -1 is 11111111... and ^ is xor so it will be like 00001111...
	var nodeMax int64 = -1 ^ (-1 << nodeBits)
	var stepMax int64 = -1 ^ (-1 << stepBits)
	var timestampMax int64 = -1 ^ (-1 << defaultTimestampBits)

	nodeShift := stepBits
	timestampShift := nodeBits + stepBits

	stepMask := stepMax
	nodeMask := nodeMax << stepBits
	var timestampMask int64 = (-1 ^ (-1 << defaultTimestampBits)) << timestampShift

	newConstructor := IDConstructor{
		timestampMask:  timestampMask,
		nodeMask:       nodeMask,
		stepMask:       stepMask,
		timestampMax:   timestampMax,
		nodeMax:        nodeMax,
		stepMax:        stepMax,
		timestampShift: timestampShift,
		nodeShift:      nodeShift,
	}

	return &newConstructor, nil
}

// GenID construct timestamp, node_id, step_cnt into snowflake ID
func (c *IDConstructor) GenID(timestamp, nodeID, stepCnt int64) (SID, error) {
	if timestamp < 0 {
		return 0, fmt.Errorf("expect timestamp %d, be higher than 0", timestamp)
	}

	if timestamp > c.timestampMax {
		return 0, fmt.Errorf("expect timestamp %d, be lower than max timestamp %d", timestamp, c.timestampMax)
	}

	if nodeID < 0 {
		return 0, fmt.Errorf("expect nodeID %d, be higher than 0", nodeID)
	}

	if nodeID > c.nodeMax {
		return 0, fmt.Errorf("expect nodeID %d, be lower than max nodeID %d", nodeID, c.nodeMax)
	}

	if stepCnt < 0 {
		return 0, fmt.Errorf("expect stepCnt %d, be higher than 0", stepCnt)
	}

	if stepCnt > c.stepMax {
		return 0, fmt.Errorf("expect stepCnt %d, be lower than max stepCnt %d", stepCnt, c.stepMax)
	}

	maskedTimestamp := (timestamp << int64(c.timestampShift)) & c.timestampMask
	maskedNodeID := (nodeID << int64(c.nodeShift)) & c.nodeMask
	maskedStepCnt := stepCnt & c.stepMask

	newSnowflakeID := SID(maskedTimestamp | maskedNodeID | maskedStepCnt)
	return newSnowflakeID, nil
}
