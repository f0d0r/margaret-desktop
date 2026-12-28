// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build linux && !gtk3

package main

/*
#cgo pkg-config: gtk4
#include <gtk/gtk.h>
#include <stdlib.h>
#include <string.h>

static int margaretBeginResize(void *windowPtr, const char *edgeName) {
	GtkWindow *window = GTK_WINDOW(windowPtr);
	GtkNative *native = gtk_widget_get_native(GTK_WIDGET(window));
	if (native == NULL) {
		return 0;
	}
	GdkSurface *surface = gtk_native_get_surface(native);
	if (surface == NULL || !GDK_IS_TOPLEVEL(surface)) {
		return 0;
	}

	GdkSurfaceEdge edge;
	if (strcmp(edgeName, "n") == 0) {
		edge = GDK_SURFACE_EDGE_NORTH;
	} else if (strcmp(edgeName, "ne") == 0) {
		edge = GDK_SURFACE_EDGE_NORTH_EAST;
	} else if (strcmp(edgeName, "e") == 0) {
		edge = GDK_SURFACE_EDGE_EAST;
	} else if (strcmp(edgeName, "se") == 0) {
		edge = GDK_SURFACE_EDGE_SOUTH_EAST;
	} else if (strcmp(edgeName, "s") == 0) {
		edge = GDK_SURFACE_EDGE_SOUTH;
	} else if (strcmp(edgeName, "sw") == 0) {
		edge = GDK_SURFACE_EDGE_SOUTH_WEST;
	} else if (strcmp(edgeName, "w") == 0) {
		edge = GDK_SURFACE_EDGE_WEST;
	} else if (strcmp(edgeName, "nw") == 0) {
		edge = GDK_SURFACE_EDGE_NORTH_WEST;
	} else {
		return 0;
	}

	GdkDisplay *display = gdk_surface_get_display(surface);
	GdkSeat *seat = gdk_display_get_default_seat(display);
	GdkDevice *device = seat ? gdk_seat_get_pointer(seat) : NULL;
	if (device == NULL) {
		return 0;
	}

	double x = 0;
	double y = 0;
	GdkModifierType state;
	if (!gdk_surface_get_device_position(surface, device, &x, &y, &state)) {
		return 0;
	}

	gdk_toplevel_begin_resize(GDK_TOPLEVEL(surface), edge, device, 1, x, y, GDK_CURRENT_TIME);
	return 1;
}
*/
import "C"

import "unsafe"

func beginNativeResize(window unsafe.Pointer, direction string) bool {
	cDirection := C.CString(direction)
	defer C.free(unsafe.Pointer(cDirection))
	return C.margaretBeginResize(window, cDirection) != 0
}
