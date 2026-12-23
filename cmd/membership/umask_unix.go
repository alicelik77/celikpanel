//go:build unix

package main

import "syscall"

// holdFolder keeps the system's clean-up of old temporary files out of the folder for as long as this
// process lives: systemd-tmpfiles passes by a folder on which somebody holds this lock (tmpfiles.d(5)).
// The number stays open on purpose; a part does not inherit it.
func holdFolder(path string) error {
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	return syscall.Flock(fd, syscall.LOCK_SH|syscall.LOCK_NB)
}

// restrictUmask is http.php's umask(0077): the database, its WAL files and the
// session files are readable by the service's own account only.
func restrictUmask() { syscall.Umask(0o077) }
