package i18n

// Generado a mano desde las plantillas/código: español -> inglés.
func init() {
	add(map[string]string{
		"En publicación":        "Publishing",
		"Completado":            "Completed",
		"Licenciado":            "Licensed",
		"Publicación terminada": "Publication finished",
		"Cancelado":             "Cancelled",
		"verificación: %d capítulos ilegibles o desaparecidos vuelven a «disponible»":                                                                      "verification: %d unreadable or missing chapters back to “available”",
		"«%s» eliminada de la app; su carpeta (%s) no se ha borrado por estar fuera de <biblioteca>/<Categoría>/<Serie>":                                   "“%s” removed from the app; its folder (%s) wasn't deleted because it is outside <library>/<Category>/<Series>",
		"«%s» eliminada de la app, pero no se pudo borrar su carpeta: %v":                                                                                  "“%s” removed from the app, but its folder couldn't be deleted: %v",
		"«%s» eliminada junto con sus archivos":                                                                                                            "“%s” deleted along with its files",
		"El sitio no responde (error %s de Cloudflare: su servidor está caído o no contesta). No es cosa de rensaigo: prueba más tarde o usa otro source.": "The site isn't responding (Cloudflare error %s: its server is down or not answering). It's not rensaigo's fault: try later or use another source.",
		"El sitio está caído o saturado (error %s). Prueba más tarde o usa otro source.":                                                                   "The site is down or overloaded (error %s). Try later or use another source.",
		"El sitio ha bloqueado la petición (error 403). Si usa Cloudflare, revisa FlareSolverr.":                                                           "The site blocked the request (error 403). If it uses Cloudflare, check FlareSolverr.",
		"El sitio no encuentra la página (error 404): puede que haya cambiado de dominio. Actualiza la extensión o revisa sus preferencias.":               "The site can't find the page (error 404): it may have changed domain. Update the extension or check its preferences.",
		"Demasiadas peticiones al sitio (error 429). Espera un rato o baja las descargas por source.":                                                      "Too many requests to the site (error 429). Wait a while or lower downloads per source.",
		"descarga":             "download",
		"descargas en pausa":   "downloads paused",
		"descargas reanudadas": "downloads resumed",
		"Descargas reanudadas": "Downloads resumed",
		"%d ajustes guardados": "%d settings saved",
		"Sin cambios":          "No changes",
		"Esta extensión necesita un navegador integrado (WebView), que rensaigo no incluye. Usa otro source para esta serie.": "This extension needs a built-in browser (WebView), which rensaigo doesn't include. Use another source for this series.",
		"Esta extensión usa una parte de Android que rensaigo no puede imitar. Usa otro source para esta serie.":              "This extension uses a part of Android that rensaigo can't emulate. Use another source for this series.",
		"Mensaje de prueba: así llegan los capítulos nuevos":                                                                  "Test message: this is how new chapters arrive",
	})
}
