// SPDX-License-Identifier: GPL-3.0-or-later
//go:build linux || darwin

package main

import (
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// openTerminal reads keys and the mouse straight from the terminal. The
// keyboard package drops what it doesn't know, mouse reports included, so this
// takes its place while the mouse is on.
func openTerminal() (<-chan terminalKey, func(), error) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return nil, nil, err
	}
	fd := int(tty.Fd()) // Fd makes reads block, so the loop asks poll first.
	before, err := unix.IoctlGetTermios(fd, getTermios)
	if err != nil {
		tty.Close()
		return nil, nil, err
	}
	raw := *before
	raw.Iflag &^= unix.ISTRIP | unix.INLCR | unix.IGNCR | unix.ICRNL | unix.IXON
	raw.Lflag &^= unix.ECHO | unix.ECHONL | unix.ICANON | unix.ISIG | unix.IEXTEN
	raw.Cc[unix.VMIN], raw.Cc[unix.VTIME] = 1, 0
	if err := unix.IoctlSetTermios(fd, setTermios, &raw); err != nil {
		tty.Close()
		return nil, nil, err
	}
	tty.WriteString("\x1b[?1003h\x1b[?1006h")
	keys, quit, done := make(chan terminalKey, 64), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		defer close(keys)
		var left []byte
		var since time.Time
		buf := make([]byte, 512)
		for {
			select {
			case <-quit:
				return
			default:
			}
			n, err := unix.Poll([]unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}, 50)
			if err != nil && err != unix.EINTR {
				return
			}
			if n > 0 {
				if n, err = unix.Read(fd, buf); err != nil || n == 0 {
					return
				}
				left, since = append(left, buf[:n]...), time.Now()
			} else if len(left) > 0 && time.Since(since) > 50*time.Millisecond {
				left = append(left, 0) // Nothing more is coming: Esc was pressed on its own.
			}
			var read []terminalKey
			read, left = readKeys(left)
			for _, k := range read {
				if k.point == nil && k.row == 0 && k.key.Key == 0 && k.key.Rune == 0 {
					continue
				}
				select {
				case keys <- k:
				case <-quit:
					return
				}
			}
		}
	}()
	return keys, func() {
		close(quit)
		<-done
		tty.WriteString("\x1b[?1003l\x1b[?1006l")
		unix.IoctlSetTermios(fd, setTermios, before)
		tty.Close()
	}, nil
}
