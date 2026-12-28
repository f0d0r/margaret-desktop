// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build linux && !gtk3

package main

/*
#cgo pkg-config: gtk4
#include <gtk/gtk.h>
#include <stdlib.h>
#include <string.h>

typedef struct {
	GtkWindow *window;
	GdkSurfaceEdge edge;
	int attempts;
} MargaretResizeRequest;

static void margaretResizeRequestFree(MargaretResizeRequest *req) {
	if (req->window != NULL) {
		g_object_unref(req->window);
	}
	g_free(req);
}

static void margaretResizeOnSurface(GdkSurface *surface, GdkSurfaceEdge edge) {
	GdkDisplay *display = gdk_surface_get_display(surface);
	GdkSeat *seat = gdk_display_get_default_seat(display);
	GdkDevice *device = seat ? gdk_seat_get_pointer(seat) : NULL;
	if (device == NULL) {
		return;
	}

	double x = 0;
	double y = 0;
	GdkModifierType state = 0;
	if (!gdk_surface_get_device_position(surface, device, &x, &y, &state)) {
		return;
	}

	gdk_toplevel_begin_resize(GDK_TOPLEVEL(surface), edge, device, 1, x, y, GDK_CURRENT_TIME);
}

static gboolean margaretTryResize(gpointer userData) {
	MargaretResizeRequest *req = userData;
	if (!GTK_IS_WINDOW(req->window)) {
		margaretResizeRequestFree(req);
		return G_SOURCE_REMOVE;
	}

	if (gtk_window_is_active(req->window)) {
		GtkNative *native = gtk_widget_get_native(GTK_WIDGET(req->window));
		GdkSurface *surface = native ? gtk_native_get_surface(native) : NULL;
		if (surface != NULL && GDK_IS_TOPLEVEL(surface)) {
			margaretResizeOnSurface(surface, req->edge);
		}
		margaretResizeRequestFree(req);
		return G_SOURCE_REMOVE;
	}

	if (++req->attempts > 100) {
		margaretResizeRequestFree(req);
		return G_SOURCE_REMOVE;
	}
	return G_SOURCE_CONTINUE;
}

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

	if (!gtk_window_is_active(window)) {
		// On an inactive window the window manager rejects the resize request
		// until activation is finished. Present the window and retry shortly
		// while the mouse button is still held.
		gtk_window_present(window);
		MargaretResizeRequest *req = g_new0(MargaretResizeRequest, 1);
		req->window = g_object_ref(window);
		req->edge = edge;
		req->attempts = 0;
		g_timeout_add(5, margaretTryResize, req);
		return 1;
	}

	margaretResizeOnSurface(surface, edge);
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
