package firmware

import (
	"os/exec"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// createNoWindow is CREATE_NO_WINDOW from the Windows API.
const createNoWindow = 0x08000000

// childProcAttr keeps a child's console off the screen.
//
// Every firmware node is a console program, and Windows gives a console
// program its own window when a GUI application starts it. A national network
// is several hundred of those, so a run that works perfectly buries the
// workbench under a wall of empty black windows.
//
// CREATE_NO_WINDOW rather than HideWindow: HideWindow asks the child to start
// its window minimised and hidden, which a console host may still flash, while
// this one is never created at all. The child keeps its stdout and stderr,
// which is what the bridge and the console log read.
//
// Dying with this process is StartChild's half: Windows does that with a job.
func childProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{CreationFlags: createNoWindow}
}

// tether is the job every child is put in. Windows ends whatever is in it when
// the last handle to it closes, and the only one is this process's: so however
// MeshBench goes, crashed or ended in Task Manager, its emulators go with it.
// One left behind holds a processor core until somebody finds it.
var tether = sync.OnceValue(func() windows.Handle {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0
	}
	var lim windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	lim.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&lim)), uint32(unsafe.Sizeof(lim))); err != nil {
		_ = windows.CloseHandle(job)
		return 0
	}
	return job
})

// StartChild starts a program that must not outlive this one. A child that
// cannot be tied still runs: Stop ends it on every ordinary way out.
func StartChild(cmd *exec.Cmd) error {
	cmd.SysProcAttr = childProcAttr()
	if err := cmd.Start(); err != nil {
		return err
	}
	job := tether()
	if job == 0 {
		return nil
	}
	h, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid)) //nolint:gosec // a process id is never negative
	if err != nil {
		return nil //nolint:nilerr // it runs, and Stop ends it
	}
	_ = windows.AssignProcessToJobObject(job, h)
	_ = windows.CloseHandle(h)
	return nil
}
