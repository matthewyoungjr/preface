package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#include <stdlib.h>
#import <Cocoa/Cocoa.h>

static bool isRunning(const char *bundleID) {
	return [NSRunningApplication runningApplicationsWithBundleIdentifier:@(bundleID)].count > 0;
}

// The dialogs of Wails need a running app, and this one comes before it.
static bool askToTryAgain(const char *title, const char *message) {
	[NSApplication sharedApplication];
	[NSApp setActivationPolicy:NSApplicationActivationPolicyRegular];
	[NSApp activateIgnoringOtherApps:YES];
	NSAlert *alert = [NSAlert new];
	alert.messageText = @(title);
	alert.informativeText = @(message);
	[alert addButtonWithTitle:@"Try Again"];
	[alert addButtonWithTitle:@"Quit"];
	return [alert runModal] == NSAlertFirstButtonReturn;
}
*/
import "C"

import "unsafe"

// waitForOldApp asks the reader to quit the old app, because it can write to its library during the copy.
// It returns false when the reader quits this app instead.
func waitForOldApp() bool {
	bundleID := C.CString(oldBundleID)
	defer C.free(unsafe.Pointer(bundleID))
	title := C.CString("Quit " + oldName + " first")
	defer C.free(unsafe.Pointer(title))
	message := C.CString(appName + " copies your library from " + oldName + ". Quit " + oldName + ", then click Try Again.")
	defer C.free(unsafe.Pointer(message))

	for C.isRunning(bundleID) {
		if !C.askToTryAgain(title, message) {
			return false
		}
	}
	return true
}
