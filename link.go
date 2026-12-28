//go:build !dtl_system

package dtl

// The library in lib/, which update.sh puts there, is linked into the program.

// #cgo linux,amd64 LDFLAGS: ${SRCDIR}/lib/linux_amd64/libdtl.a
// #cgo linux,arm64 LDFLAGS: ${SRCDIR}/lib/linux_arm64/libdtl.a
// #cgo linux LDFLAGS: -lm -ldl -lpthread
// #cgo darwin,amd64 LDFLAGS: ${SRCDIR}/lib/darwin_amd64/libdtl.a
// #cgo darwin,arm64 LDFLAGS: ${SRCDIR}/lib/darwin_arm64/libdtl.a
import "C"
