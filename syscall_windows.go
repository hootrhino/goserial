//go:build windows
// +build windows

package serial

// Windows api calls

//go:generate go run golang.org/x/sys/windows/mkwinsyscall -output zsyscall_windows.go $GOFILE

//sys GetCommState(handle windows.Handle, dcb *c_DCB) (err error)
//sys SetCommState(handle windows.Handle, dcb *c_DCB) (err error)
//sys GetCommTimeouts(handle windows.Handle, timeouts *c_COMMTIMEOUTS) (err error)
//sys SetCommTimeouts(handle windows.Handle, timeouts *c_COMMTIMEOUTS) (err error)
