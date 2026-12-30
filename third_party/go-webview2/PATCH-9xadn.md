Còpia de github.com/jchv/go-webview2 v0.0.0-20260205173254-56598839c808 (MIT).

Canvis locals:

- NavigationStarting i NewWindowRequested. Una navegació fora de l'origen permès es pot cancel·lar, i una finestra nova no s'obre dins del control.
- `WindowOptions.CloseHides`: WM_CLOSE amaga la finestra i no la destrueix. S'aplica abans de `ShowWindow`, també mentre `Embed` processa missatges.
- `Embed` torna `false` si `GetMessage` retorna 0 o -1 abans d'inicialitzar, o si el WebView no s'ha creat. No crida `Init` amb `e.webview` nul. Un error en crear l'entorn o el controlador ja no fa `log.Fatalf`.
- La finestra es col·loca dins l'àrea útil del monitor, no de la pantalla sencera.
- `WebViewOptions.WindowCreated`: es crida al fil de la UI quan la finestra ja existeix, abans d'`Embed`, perquè l'app pugui atendre mostrar, amagar i sortir mentre WebView2 encara carrega.
- `WebViewOptions.NavigationDone`: es crida quan acaba una navegació, amb la URI actual.
- `WebView.CloseBrowser`: tanca el controlador de WebView2 perquè el procés del navegador surti en plegar l'app.
