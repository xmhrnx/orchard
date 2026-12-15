//go:build darwin && !ios && cgo

package shell

/*
#cgo CFLAGS: -xobjective-c -fobjc-arc
#cgo LDFLAGS: -framework QuartzCore
#import <Foundation/Foundation.h>
#import <QuartzCore/CAMetalLayer.h>
#include <stdint.h>

static void orchardLimitDrawables(uintptr_t handle) {
    @autoreleasepool {
        if (@available(macOS 10.13.2, *)) {
            CALayer *layer = (__bridge CALayer *)(void *)handle;
            if ([layer isKindOfClass:[CAMetalLayer class]]) {
                ((CAMetalLayer *)layer).maximumDrawableCount = 2;
            }
        }
    }
}
*/
import "C"

import (
	"gioui.org/app"
	"gioui.org/io/event"
)

// WindowEvents configures each new Metal layer before its first frame.
// Gio waits for the preceding frame, so two drawables allow presentation
// and drawing without reserving a third full-resolution Retina surface.
func WindowEvents(_ func(func())) func(event.Event) {
	return func(e event.Event) {
		if v, ok := e.(app.AppKitViewEvent); ok && v.Layer != 0 {
			C.orchardLimitDrawables(C.uintptr_t(v.Layer))
		}
	}
}
