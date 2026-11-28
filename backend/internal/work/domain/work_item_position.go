package domain

import (
	"errors"
	"math"
)

const (
	// WorkItemPositionStep is the default spacing between consecutive Work Items in a Status column.
	WorkItemPositionStep = 1024.0
	// WorkItemMinPositionGap triggers column rebalancing when two neighbor positions get too close.
	WorkItemMinPositionGap = 1e-6
)

var (
	// ErrInvalidWorkItemPosition reports a non-finite or negative Work Item position.
	ErrInvalidWorkItemPosition = errors.New("position must be a finite non-negative number")
	// ErrInvalidPlacement reports invalid before/after Work Item placement anchors.
	ErrInvalidPlacement = errors.New("before_work_item_id and after_work_item_id must reference valid work items in the target status")
)

// PositionedWorkItem carries the ordering position of a Work Item inside a Status column.
type PositionedWorkItem struct {
	ID       WorkItemID
	Position float64
}

// ValidateWorkItemPosition checks that pos is finite and non-negative.
func ValidateWorkItemPosition(pos float64) error {
	if math.IsNaN(pos) || math.IsInf(pos, 0) || pos < 0 {
		return ErrInvalidWorkItemPosition
	}
	return nil
}

// ParsePlacementRef parses a Work Item UUID anchor for relative board ordering.
func ParsePlacementRef(raw string) (WorkItemID, error) {
	id, ok := parseUUID(raw)
	if !ok {
		return "", ErrInvalidPlacement
	}
	return WorkItemID(id), nil
}

// NextColumnPosition returns the append position for a Work Item entering a Status column.
func NextColumnPosition(ordered []PositionedWorkItem) float64 {
	if len(ordered) == 0 {
		return WorkItemPositionStep
	}
	maxPos := ordered[0].Position
	for _, item := range ordered[1:] {
		if item.Position > maxPos {
			maxPos = item.Position
		}
	}
	return maxPos + WorkItemPositionStep
}

// ComputePlacementPosition calculates the new position for movingID relative to
// optional beforeID and/or afterID anchors inside ordered. When the available gap
// is narrower than WorkItemMinPositionGap, it returns a full rebalanced map for
// every item in the column (including movingID).
func ComputePlacementPosition(
	ordered []PositionedWorkItem,
	movingID WorkItemID,
	beforeID, afterID *WorkItemID,
) (float64, map[WorkItemID]float64, error) {
	if isSelfAnchor(movingID, beforeID, afterID) {
		return 0, nil, ErrInvalidPlacement
	}
	others := excludeWorkItem(ordered, movingID)
	beforeIdx, afterIdx, err := resolveAnchorIndices(others, beforeID, afterID)
	if err != nil {
		return 0, nil, err
	}
	insertIdx, low, high, appendEnd := placementBounds(others, beforeIdx, afterIdx)
	if appendEnd {
		return low + WorkItemPositionStep, nil, nil
	}
	if high-low < WorkItemMinPositionGap {
		rebalanced := rebalanceWithInsert(others, movingID, insertIdx)
		return rebalanced[movingID], rebalanced, nil
	}
	return (low + high) / 2, nil, nil
}

func isSelfAnchor(movingID WorkItemID, beforeID, afterID *WorkItemID) bool {
	if beforeID != nil && *beforeID == movingID {
		return true
	}
	return afterID != nil && *afterID == movingID
}

func excludeWorkItem(ordered []PositionedWorkItem, movingID WorkItemID) []PositionedWorkItem {
	others := make([]PositionedWorkItem, 0, len(ordered))
	for _, item := range ordered {
		if item.ID != movingID {
			others = append(others, item)
		}
	}
	return others
}

func resolveAnchorIndices(others []PositionedWorkItem, beforeID, afterID *WorkItemID) (int, int, error) {
	beforeIdx, afterIdx := -1, -1
	if beforeID != nil {
		beforeIdx = indexOfPositioned(others, *beforeID)
		if beforeIdx == -1 {
			return -1, -1, ErrInvalidPlacement
		}
	}
	if afterID != nil {
		afterIdx = indexOfPositioned(others, *afterID)
		if afterIdx == -1 {
			return -1, -1, ErrInvalidPlacement
		}
	}
	if beforeIdx != -1 && afterIdx != -1 && afterIdx >= beforeIdx {
		return -1, -1, ErrInvalidPlacement
	}
	return beforeIdx, afterIdx, nil
}

func indexOfPositioned(items []PositionedWorkItem, id WorkItemID) int {
	for i, item := range items {
		if item.ID == id {
			return i
		}
	}
	return -1
}

func placementBounds(others []PositionedWorkItem, beforeIdx, afterIdx int) (int, float64, float64, bool) {
	if beforeIdx != -1 && afterIdx != -1 {
		return afterIdx + 1, others[afterIdx].Position, others[beforeIdx].Position, false
	}
	if beforeIdx != -1 {
		low := 0.0
		if beforeIdx > 0 {
			low = others[beforeIdx-1].Position
		}
		return beforeIdx, low, others[beforeIdx].Position, false
	}
	low := others[afterIdx].Position
	if afterIdx+1 >= len(others) {
		return len(others), low, 0, true
	}
	return afterIdx + 1, low, others[afterIdx+1].Position, false
}

func rebalanceWithInsert(others []PositionedWorkItem, movingID WorkItemID, insertIdx int) map[WorkItemID]float64 {
	rebalanced := make(map[WorkItemID]float64, len(others)+1)
	slot := 1
	for i, item := range others {
		if i == insertIdx {
			rebalanced[movingID] = float64(slot) * WorkItemPositionStep
			slot++
		}
		rebalanced[item.ID] = float64(slot) * WorkItemPositionStep
		slot++
	}
	if insertIdx >= len(others) {
		rebalanced[movingID] = float64(slot) * WorkItemPositionStep
	}
	return rebalanced
}
