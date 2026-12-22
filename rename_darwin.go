package main

// #include <stdio.h>
// #include <stdlib.h>
import "C"
import (
	"os"
	"unsafe"
)

func renameExclusive(src, dst string) error {
	from, to := C.CString(src), C.CString(dst)
	defer C.free(unsafe.Pointer(from))
	defer C.free(unsafe.Pointer(to))
	if rc, err := C.renamex_np(from, to, C.RENAME_EXCL); rc != 0 {
		return &os.LinkError{Op: "move", Old: src, New: dst, Err: err}
	}
	return nil
}
