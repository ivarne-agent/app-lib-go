package api

import (
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/appfiles"
)

// autoCreatedIn is whether entering the task creates a data element of this type: appLogic.autoCreate, and the task is
// in taskIds.
func autoCreatedIn(d *appfiles.DataType, taskID string) bool {
	return d.IsFormData() && d.AutoCreate() && d.BoundTo(taskID)
}

// conflictsWith is DataTypeExtensions.HasTaskBindingConflict: the data type lists tasks and the current one is not
// among them.
func conflictsWith(d *appfiles.DataType, in *instance.Instance) bool {
	return d.HasTaskBinding() && !d.BoundTo(currentTaskID(in))
}

// writable is DataTypeExtensions.IsWritableInCurrentTask.
func writable(d *appfiles.DataType, in *instance.Instance, el instance.DataElement) bool {
	return !conflictsWith(d, in) && (d.HasTaskBinding() || !el.Locked)
}

func currentTaskID(in *instance.Instance) string {
	if in == nil || in.Process == nil || in.Process.CurrentTask == nil {
		return ""
	}
	return in.Process.CurrentTask.ElementID
}
