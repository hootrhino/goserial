package serial

import (
	"fmt"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

type port struct {
	handle      windows.Handle
	oldDCB      c_DCB
	oldTimeouts c_COMMTIMEOUTS
}

// New allocates and returns a new serial port controller.
func New() Port {
	return &port{
		handle: windows.InvalidHandle,
	}
}

// Open connects to the given serial port.
func (p *port) Open(c *Config) (err error) {
	p.handle, err = newHandle(c)
	if err != nil {
		return
	}
	defer func() {
		if err != nil {
			windows.CloseHandle(p.handle)
			p.handle = windows.InvalidHandle
		}
	}()
	err = p.setSerialConfig(c)
	if err != nil {
		return
	}
	err = p.setTimeouts(c)
	return
}

func (p *port) Close() (err error) {
	if p.handle == windows.InvalidHandle {
		return
	}
	err1 := SetCommTimeouts(p.handle, &p.oldTimeouts)
	err2 := SetCommState(p.handle, &p.oldDCB)
	err = windows.CloseHandle(p.handle)
	if err == nil {
		if err1 == nil {
			err = err2
		} else {
			err = err1
		}
	}
	p.handle = windows.InvalidHandle
	return
}

// Read reads from serial port.
// It is blocked until data received or timeout after p.timeout.
func (p *port) Read(b []byte) (n int, err error) {
	var done uint32
	if err = windows.ReadFile(p.handle, b, &done, nil); err != nil {
		return
	}
	if done == 0 {
		err = ErrTimeout
		return
	}
	n = int(done)
	return
}

func (p *port) ReadFull(b []byte, timeoutMs int) (int, error) {
	total := 0
	start := time.Now()

	for total < len(b) {
		remaining := len(b) - total
		n := remaining
		buf := b[total:]

		var done uint32
		err := windows.ReadFile(p.handle, buf[:n], &done, nil)
		if err != nil {
			return total, err
		}
		if done == 0 {
			if time.Since(start) > time.Duration(timeoutMs)*time.Millisecond {
				return total, ErrTimeout
			}
			time.Sleep(1 * time.Millisecond)
			continue
		}
		total += int(done)
	}

	return total, nil
}

// Write writes data to the serial port.
func (p *port) Write(b []byte) (n int, err error) {
	var done uint32
	if err = windows.WriteFile(p.handle, b, &done, nil); err != nil {
		return
	}
	n = int(done)
	return
}

func (p *port) setTimeouts(c *Config) error {
	var timeouts c_COMMTIMEOUTS
	// Read and write timeout
	if c.Timeout > 0 {
		timeout := toDWORD(int(c.Timeout.Nanoseconds() / 1e6))
		// wait until a byte arrived or time out
		timeouts.ReadIntervalTimeout = c_MAXDWORD
		timeouts.ReadTotalTimeoutMultiplier = c_MAXDWORD
		timeouts.ReadTotalTimeoutConstant = timeout
		timeouts.WriteTotalTimeoutMultiplier = timeout
		timeouts.WriteTotalTimeoutConstant = timeout
	}
	var err error
	err = GetCommTimeouts(p.handle, &p.oldTimeouts)
	if err != nil {
		return err
	}
	err = SetCommTimeouts(p.handle, &timeouts)
	if err != nil {
		return err
	}
	return err
}

func (p *port) setSerialConfig(c *Config) error {
	var dcb c_DCB
	if c.BaudRate == 0 {
		dcb.BaudRate = 9600
	} else {
		dcb.BaudRate = toDWORD(c.BaudRate)
	}
	// Data bits
	if c.DataBits == 0 {
		dcb.ByteSize = 8
	} else {
		dcb.ByteSize = toBYTE(c.DataBits)
	}
	// Stop bits
	switch c.StopBits {
	case 0, 1:
		// Default is one stop bit.
		dcb.StopBits = c_ONESTOPBIT
	case 2:
		dcb.StopBits = c_TWOSTOPBITS
	default:
		return fmt.Errorf("serial: unsupported stop bits %v", c.StopBits)
	}
	// Parity
	switch c.Parity {
	case "", "E":
		// Default parity mode is Even.
		dcb.Parity = c_EVENPARITY
		dcb.Pad_cgo_0[0] |= 0x02 // fParity
	case "O":
		dcb.Parity = c_ODDPARITY
		dcb.Pad_cgo_0[0] |= 0x02 // fParity
	case "N":
		dcb.Parity = c_NOPARITY
	default:
		return fmt.Errorf("serial: unsupported parity %v", c.Parity)
	}
	dcb.Pad_cgo_0[0] |= 0x01 // fBinary

	err := GetCommState(p.handle, &p.oldDCB)
	if err != nil {
		return err
	}
	return SetCommState(p.handle, &dcb)
}

func newHandle(c *Config) (handle windows.Handle, err error) {
	address := c.Address
	if !strings.HasPrefix(address, `\\.\`) {
		address = `\\.\` + address
	}
	ptr, err := windows.UTF16PtrFromString(address)
	if err != nil {
		return 0, err
	}
	return windows.CreateFile(
		ptr,
		windows.GENERIC_READ|windows.GENERIC_WRITE,
		0,                     // dwShareMode: 0 for exclusive access
		nil,                   // lpSecurityAttributes: nil for default security
		windows.OPEN_EXISTING, // dwCreationDisposition: open an existing port
		0,                     // dwFlagsAndAttributes: 0 for default
		0,                     // hTemplateFile: 0 for no template
	)
}
