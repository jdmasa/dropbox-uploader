// Package i18n holds the few texts shown by the Go side (native dialogs,
// notifications, the browser sign-in page). Everything in the app window is
// translated in frontend/src/i18n.js; errors are sent there as "err.code" keys.
package i18n

import "fmt"

const Default = "ca"

var dict = map[string]map[string]string{
	"ca": {
		"close.title":     "Encara s'estan pujant fitxers",
		"close.message":   "Alguns fitxers encara s'estan pujant.\n\nSi tanques ara, continuaran la propera vegada que obris Dropbox Uploader.\n\nVols tancar igualment?",
		"yes":             "Sí",
		"no":              "No",
		"notify.done":     "Fitxers pujats: %d.",
		"notify.skip":     " Ja eren a Dropbox: %d.",
		"notify.fail":     " No s'han pogut pujar: %d.",
		"pick.folder":     "Tria una carpeta",
		"pick.files":      "Tria fotos i vídeos",
		"filter.media":    "Fotos i vídeos",
		"filter.all":      "Tots els fitxers",
		"login.okTitle":   "Fet!",
		"login.okText":    "Ja pots tancar aquesta pestanya del navegador i tornar a Dropbox Uploader.",
		"login.errTitle":  "Alguna cosa ha anat malament",
		"login.errText":   "Torna a Dropbox Uploader i torna-ho a provar.",
		"wv.required":     "Aquesta aplicació necessita Microsoft WebView2. Prem D'acord per descarregar-lo i instal·lar-lo (pot trigar uns minuts).",
		"wv.update":       "Cal actualitzar Microsoft WebView2. Prem D'acord per descarregar-lo i instal·lar-lo (pot trigar uns minuts).",
		"wv.missing":      "Falten components",
		"wv.notInstalled": "Microsoft WebView2 no està instal·lat",
		"wv.error":        "Error",
		"wv.failed":       "No s'ha pogut instal·lar Microsoft WebView2. Torna-ho a provar.",
		"wv.download":     "Aquesta aplicació necessita Microsoft WebView2. Prem D'acord per obrir la pàgina de descàrrega. Versió mínima: ",
		"wv.pressOK":      "Prem D'acord per instal·lar-lo.",
		"wv.admin":        "Aquesta aplicació necessita Microsoft WebView2. Demana-ho a qui administra l'ordinador.",
		"wv.crash":        "La finestra de l'aplicació ha deixat de funcionar i s'ha de tancar. Torna-la a obrir: les pujades continuaran on s'havien quedat.",
	},
	"es": {
		"close.title":     "Todavía se están subiendo archivos",
		"close.message":   "Algunos archivos todavía se están subiendo.\n\nSi cierras ahora, continuarán la próxima vez que abras Dropbox Uploader.\n\n¿Cerrar de todos modos?",
		"yes":             "Sí",
		"no":              "No",
		"notify.done":     "Archivos subidos: %d.",
		"notify.skip":     " Ya estaban en Dropbox: %d.",
		"notify.fail":     " No se han podido subir: %d.",
		"pick.folder":     "Elige una carpeta",
		"pick.files":      "Elige fotos y vídeos",
		"filter.media":    "Fotos y vídeos",
		"filter.all":      "Todos los archivos",
		"login.okTitle":   "¡Listo!",
		"login.okText":    "Ya puedes cerrar esta pestaña del navegador y volver a Dropbox Uploader.",
		"login.errTitle":  "Algo ha salido mal",
		"login.errText":   "Vuelve a Dropbox Uploader e inténtalo de nuevo.",
		"wv.required":     "Esta aplicación necesita Microsoft WebView2. Pulsa Aceptar para descargarlo e instalarlo (puede tardar unos minutos).",
		"wv.update":       "Hay que actualizar Microsoft WebView2. Pulsa Aceptar para descargarlo e instalarlo (puede tardar unos minutos).",
		"wv.missing":      "Faltan componentes",
		"wv.notInstalled": "Microsoft WebView2 no está instalado",
		"wv.error":        "Error",
		"wv.failed":       "No se ha podido instalar Microsoft WebView2. Vuelve a intentarlo.",
		"wv.download":     "Esta aplicación necesita Microsoft WebView2. Pulsa Aceptar para abrir la página de descarga. Versión mínima: ",
		"wv.pressOK":      "Pulsa Aceptar para instalarlo.",
		"wv.admin":        "Esta aplicación necesita Microsoft WebView2. Pídeselo a quien administra el ordenador.",
		"wv.crash":        "La ventana de la aplicación ha dejado de funcionar y tiene que cerrarse. Vuelve a abrirla: las subidas seguirán donde se quedaron.",
	},
	"en": {
		"close.title":     "Uploads are still running",
		"close.message":   "Some files are still uploading.\n\nIf you close now, they will continue the next time you open Dropbox Uploader.\n\nClose anyway?",
		"yes":             "Yes",
		"no":              "No",
		"notify.done":     "%d files uploaded.",
		"notify.skip":     " %d were already in Dropbox.",
		"notify.fail":     " %d could not be uploaded.",
		"pick.folder":     "Choose a folder",
		"pick.files":      "Choose photos and videos",
		"filter.media":    "Photos and videos",
		"filter.all":      "All files",
		"login.okTitle":   "All set!",
		"login.okText":    "You can close this browser tab and go back to Dropbox Uploader.",
		"login.errTitle":  "Something went wrong",
		"login.errText":   "Please go back to Dropbox Uploader and try again.",
		"wv.required":     "This app needs Microsoft WebView2. Press OK to download and install it (this may take a few minutes).",
		"wv.update":       "Microsoft WebView2 needs updating. Press OK to download and install it (this may take a few minutes).",
		"wv.missing":      "Missing requirements",
		"wv.notInstalled": "Microsoft WebView2 is not installed",
		"wv.error":        "Error",
		"wv.failed":       "Microsoft WebView2 could not be installed. Please try again.",
		"wv.download":     "This app needs Microsoft WebView2. Press OK to open the download page. Minimum version: ",
		"wv.pressOK":      "Press OK to install it.",
		"wv.admin":        "This app needs Microsoft WebView2. Please ask whoever manages this computer.",
		"wv.crash":        "The app window stopped working and has to close. Open it again: uploads will continue where they stopped.",
	},
}

// Valid reports whether lang is a supported language code.
func Valid(lang string) bool {
	_, ok := dict[lang]
	return ok
}

// T returns the text for key in lang (falling back to Catalan, then the key),
// formatted with args when given.
func T(lang, key string, args ...any) string {
	s, ok := dict[lang][key]
	if !ok {
		if s, ok = dict[Default][key]; !ok {
			s = key
		}
	}
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}
