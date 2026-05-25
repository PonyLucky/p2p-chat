//go:build linux

package tray

/*
#cgo pkg-config: glib-2.0
#include <glib.h>
#include <string.h>

static void appindicator_log_handler(
	const gchar *log_domain,
	GLogLevelFlags log_level,
	const gchar *message,
	gpointer user_data
) {
	if (strstr(message, "deprecated") != NULL) {
		return;
	}
	g_log_default_handler(log_domain, log_level, message, user_data);
}

static void init_log_handlers(void) {
	g_log_set_handler(
		"libayatana-appindicator",
		G_LOG_LEVEL_WARNING,
		appindicator_log_handler,
		NULL
	);
}
*/
import "C"

func init() {
	C.init_log_handlers()
}
