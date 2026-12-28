// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build linux && gtk3

package main

/*
#cgo pkg-config: gtk+-3.0
#include <gtk/gtk.h>
#include <stdlib.h>
#include <string.h>

static int margaretBeginResize(void *windowPtr, const char *edgeName) {
	GtkWindow *window = GTK_WINDOW(windowPtr);
	GdkWindow *gdkWindow = gtk_widget_get_window(GTK_WIDGET(window));
	if (gdkWindow == NULL) {
		return 0;
	}

	GdkWindowEdge edge;
	if (strcmp(edgeName, "n") == 0) {
		edge = GDK_WINDOW_EDGE_NORTH;
	} else if (strcmp(edgeName, "ne") == 0) {
		edge = GDK_WINDOW_EDGE_NORTH_EAST;
	} else if (strcmp(edgeName, "e") == 0) {
		edge = GDK_WINDOW_EDGE_EAST;
	} else if (strcmp(edgeName, "se") == 0) {
		edge = GDK_WINDOW_EDGE_SOUTH_EAST;
	} else if (strcmp(edgeName, "s") == 0) {
		edge = GDK_WINDOW_EDGE_SOUTH;
	} else if (strcmp(edgeName, "sw") == 0) {
		edge = GDK_WINDOW_EDGE_SOUTH_WEST;
	} else if (strcmp(edgeName, "w") == 0) {
		edge = GDK_WINDOW_EDGE_WEST;
	} else if (strcmp(edgeName, "nw") == 0) {
		edge = GDK_WINDOW_EDGE_NORTH_WEST;
	} else {
		return 0;
	}

	GdkDisplay *display = gdk_window_get_display(gdkWindow);
	GdkSeat *seat = gdk_display_get_default_seat(display);
	GdkDevice *device = seat ? gdk_seat_get_pointer(seat) : NULL;
	if (device == NULL) {
		return 0;
	}

	gint x = 0;
	gint y = 0;
	GdkModifierType state;
	gdk_window_get_device_position(gdkWindow, device, &x, &y, &state);

	gint originX = 0;
	gint originY = 0;
	gdk_window_get_origin(gdkWindow, &originX, &originY);

	gtk_window_begin_resize_drag(window, edge, 1, originX + x, originY + y, GDK_CURRENT_TIME);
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
