package appplatform

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/unix"
)

const ComposeValidationWorkerFlag = "--compose-validation-worker"

// RunComposeValidationWorker runs only in the disposable validation child,
// before executing the real Compose CLI. Landlock rules apply to the CLI
// and its descendants. The parent separately creates a private network
// namespace and removes privileges and inherited environment.
func RunComposeValidationWorker(args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("invalid Compose validation worker arguments")
	}
	work, binary := args[0], args[1]
	resolved, err := filepath.EvalSymlinks(work)
	if err != nil || resolved != work || filepath.Dir(work) != "/tmp" || !strings.HasPrefix(filepath.Base(work), "nexvia-compose-sandbox-") {
		return fmt.Errorf("invalid Compose validation workspace")
	}
	if !filepath.IsAbs(binary) || (filepath.Base(binary) != "docker" && filepath.Base(binary) != "docker-compose") {
		return fmt.Errorf("invalid Compose parser binary")
	}
	runtime.LockOSThread()
	abi, _, errno := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, 0, 0, unix.LANDLOCK_CREATE_RULESET_VERSION)
	if errno != 0 || abi < 3 {
		return fmt.Errorf("Compose validation requires Landlock ABI >= 3: %v", errno)
	}
	// Handle every filesystem action available on the running ABI. Only
	// explicit paths below are granted read/execute or workspace writes.
	handled := uint64(unix.LANDLOCK_ACCESS_FS_EXECUTE | unix.LANDLOCK_ACCESS_FS_WRITE_FILE |
		unix.LANDLOCK_ACCESS_FS_READ_FILE | unix.LANDLOCK_ACCESS_FS_READ_DIR |
		unix.LANDLOCK_ACCESS_FS_REMOVE_DIR | unix.LANDLOCK_ACCESS_FS_REMOVE_FILE |
		unix.LANDLOCK_ACCESS_FS_MAKE_CHAR | unix.LANDLOCK_ACCESS_FS_MAKE_DIR |
		unix.LANDLOCK_ACCESS_FS_MAKE_REG | unix.LANDLOCK_ACCESS_FS_MAKE_SOCK |
		unix.LANDLOCK_ACCESS_FS_MAKE_FIFO | unix.LANDLOCK_ACCESS_FS_MAKE_BLOCK |
		unix.LANDLOCK_ACCESS_FS_MAKE_SYM | unix.LANDLOCK_ACCESS_FS_REFER | unix.LANDLOCK_ACCESS_FS_TRUNCATE)
	if abi >= 5 {
		handled |= unix.LANDLOCK_ACCESS_FS_IOCTL_DEV
	}
	fd, _, errno := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, uintptr(unsafe.Pointer(&handled)), unsafe.Sizeof(handled), 0)
	if errno != 0 {
		return fmt.Errorf("create Compose filesystem policy: %w", errno)
	}
	defer unix.Close(int(fd))
	readExec := uint64(unix.LANDLOCK_ACCESS_FS_READ_FILE | unix.LANDLOCK_ACCESS_FS_READ_DIR | unix.LANDLOCK_ACCESS_FS_EXECUTE)
	add := func(path string, access uint64, required bool) error {
		parent, err := unix.Open(path, unix.O_PATH|unix.O_CLOEXEC, 0)
		if err != nil {
			if !required && os.IsNotExist(err) {
				return nil
			}
			return err
		}
		defer unix.Close(parent)
		attr := unix.LandlockPathBeneathAttr{Allowed_access: access, Parent_fd: int32(parent)}
		_, _, errno := unix.Syscall6(unix.SYS_LANDLOCK_ADD_RULE, fd, unix.LANDLOCK_RULE_PATH_BENEATH, uintptr(unsafe.Pointer(&attr)), 0, 0, 0)
		if errno != 0 {
			return fmt.Errorf("grant Compose access to %s: %w", path, errno)
		}
		return nil
	}
	for _, path := range []string{"/usr/bin", "/usr/sbin", "/usr/lib", "/usr/lib64", "/usr/libexec", "/usr/local/bin", "/usr/local/lib", "/usr/local/libexec", "/bin", "/sbin", "/lib", "/lib64"} {
		if err := add(path, readExec, false); err != nil {
			return err
		}
	}
	for _, path := range []string{"/etc/ld.so.cache", "/etc/localtime", "/dev/urandom", "/dev/null"} {
		if err := add(path, unix.LANDLOCK_ACCESS_FS_READ_FILE, false); err != nil {
			return err
		}
	}
	workspaceAccess := handled &^ (unix.LANDLOCK_ACCESS_FS_EXECUTE | unix.LANDLOCK_ACCESS_FS_MAKE_BLOCK | unix.LANDLOCK_ACCESS_FS_MAKE_CHAR | unix.LANDLOCK_ACCESS_FS_IOCTL_DEV)
	if err := add(work, workspaceAccess, true); err != nil {
		return err
	}
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return err
	}
	_, _, errno = unix.Syscall(unix.SYS_LANDLOCK_RESTRICT_SELF, fd, 0, 0)
	if errno != 0 {
		return fmt.Errorf("restrict Compose parser: %w", errno)
	}
	return unix.Exec(binary, append([]string{binary}, args[2:]...), os.Environ())
}
