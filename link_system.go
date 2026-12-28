//go:build dtl_system

package dtl

// With -tags dtl_system, the libdtl that the system's linker finds is used.

// #cgo LDFLAGS: -ldtl
import "C"
