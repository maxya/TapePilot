package engine

// CheckCapacityBudget reserves ten percent of native capacity and the complete
// metadata bound for the commit. Passing remains advisory because EOM can occur.
func CheckCapacityBudget(capacity, used, estimated int64) error {
	if capacity <= 0 || used < 0 || estimated < 0 {
		return ErrCapacity
	}
	budget := capacity/10*9 + capacity%10*9/10
	remaining := budget - used
	if remaining < 1048576 || estimated > remaining-1048576 {
		return ErrCapacity
	}
	return nil
}
