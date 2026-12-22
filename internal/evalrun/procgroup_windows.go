// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package evalrun

import (
	"fmt"
	"os/exec"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

// This file follows internal/workers/procgroup_windows.go, which documents the
// Win32 choices (suspended start, NtResumeProcess) in full.

const (
	jobObjectExtendedLimitInformation = 9
	jobLimitKillOnJobClose            = 0x2000
	processSetQuota                   = 0x0100
	processTerminate                  = 0x0001
	processSuspendResume              = 0x0800
	createSuspended                   = 0x00000004
)

var (
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procCreateJobObject    = kernel32.NewProc("CreateJobObjectW")
	procSetInformationJob  = kernel32.NewProc("SetInformationJobObject")
	procAssignProcessToJob = kernel32.NewProc("AssignProcessToJobObject")
	procTerminateJobObject = kernel32.NewProc("TerminateJobObject")
	procNtResumeProcess    = syscall.NewLazyDLL("ntdll.dll").NewProc("NtResumeProcess")
)

// Mirrors JOBOBJECT_EXTENDED_LIMIT_INFORMATION; uintptr fields keep the layout
// right on 32-bit and 64-bit Windows.
type jobBasicLimits struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}

type jobExtendedLimits struct {
	Basic                 jobBasicLimits
	IoInfo                [6]uint64
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

type stepJob struct {
	handle    syscall.Handle
	assigned  atomic.Bool
	suspended bool // created suspended; adoptProcess must resume it
}

// jobs maps a command to its Job Object until it is released.
var jobs sync.Map // *exec.Cmd -> *stepJob

// ownProcessGroup prepares a Job Object that ends its whole tree when closed
// and starts the command suspended, so it spawns nothing before adoptProcess
// puts it in the job. Without a job, killGroup falls back to taskkill.
func ownProcessGroup(cmd *exec.Cmd) {
	h, err := newKillOnCloseJob()
	if err != nil {
		return
	}
	job := &stepJob{handle: h}
	if procNtResumeProcess.Find() == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createSuspended}
		job.suspended = true
	}
	jobs.Store(cmd, job)
}

func newKillOnCloseJob() (syscall.Handle, error) {
	r, _, err := procCreateJobObject.Call(0, 0)
	if r == 0 {
		return 0, err
	}
	h := syscall.Handle(r)
	info := jobExtendedLimits{}
	info.Basic.LimitFlags = jobLimitKillOnJobClose
	ok, _, err := procSetInformationJob.Call(r, jobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info))
	if ok == 0 {
		_ = syscall.CloseHandle(h)
		return 0, err
	}
	return h, nil
}

// adoptProcess puts the started command in its Job Object, then resumes it. A
// suspended command that cannot be opened or resumed is killed and reported, so
// the step fails instead of hanging or passing for a normal exit.
func adoptProcess(cmd *exec.Cmd) error {
	v, ok := jobs.Load(cmd)
	if !ok || cmd.Process == nil {
		return nil
	}
	job := v.(*stepJob)
	ph, err := syscall.OpenProcess(processSetQuota|processTerminate|processSuspendResume, false, uint32(cmd.Process.Pid))
	if err != nil {
		if !job.suspended {
			return nil
		}
		_ = cmd.Process.Kill()
		return fmt.Errorf("open the started process: %w", err)
	}
	defer syscall.CloseHandle(ph)
	if r, _, _ := procAssignProcessToJob.Call(uintptr(job.handle), uintptr(ph)); r != 0 {
		job.assigned.Store(true)
	}
	if job.suspended {
		if status, _, _ := procNtResumeProcess.Call(uintptr(ph)); int32(uint32(status)) < 0 {
			_ = cmd.Process.Kill()
			return fmt.Errorf("resume the started process: status %#x", uint32(status))
		}
	}
	return nil
}

// releaseProcess closes the command's Job Object, which ends anything an
// exited command left running. It never uses the pid, which Windows may have
// given to another process by then.
func releaseProcess(cmd *exec.Cmd) {
	if v, ok := jobs.LoadAndDelete(cmd); ok {
		_ = syscall.CloseHandle(v.(*stepJob).handle)
	}
}

// killGroup stops the tree of a command that is still running: its Job Object,
// otherwise taskkill /T, and the process alone as the last resort. The job
// stays for releaseProcess to close.
func killGroup(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	if v, ok := jobs.Load(cmd); ok && v.(*stepJob).assigned.Load() {
		if r, _, _ := procTerminateJobObject.Call(uintptr(v.(*stepJob).handle), 1); r != 0 {
			return nil
		}
	}
	if exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run() == nil {
		return nil
	}
	return cmd.Process.Kill()
}
