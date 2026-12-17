# Spese

Dashboard personale in italiano per Firefly III. Apri **Oggi** per vedere il margine di fine mese, le categorie che sono cambiate e l’andamento del patrimonio. Tocca una cifra per risalire ai movimenti. Inserimenti e correzioni si fanno in Firefly.

<img src="docs/screenshots/oggi.png" width="320" alt="Oggi su iPhone con dati dimostrativi, margine, entrate, uscite e risparmio">

## Avvio

Servono Go 1.25 o successivo e accesso in lettura al modulo privato `github.com/prodzombie/shored`. Con l’autenticazione GitHub già configurata per il download di moduli privati, la demo include dodici mesi di dati sintetici e la SPA precompilata.

```sh
make run-demo
```

Apri [localhost:8080](http://127.0.0.1:8080). La demo ignora le credenziali Firefly. Per usare i tuoi dati copia `.env.example` in `.env`, imposta le variabili e avvia `make run`.

| Variabile | Uso |
| --- | --- |
| `FIREFLY_BASE_URL` | Indirizzo di Firefly raggiungibile da Go, senza il suffisso `/api/v1`. Usa HTTPS fuori da localhost. |
| `FIREFLY_TOKEN_FILE` | Percorso del file privato contenente il solo token. Go lo legge all’avvio. |
| `FIREFLY_PUBLIC_URL` | Indirizzo usato nei link del browser. Se omesso vale `FIREFLY_BASE_URL`. |
| `SPESE_HOST`, `SPESE_PORT` | Per impostazione iniziale il server ascolta su `127.0.0.1:8080`. |
| `SPESE_TIMEZONE` | Fuso dei mesi e dei movimenti, inizialmente `Europe/Rome`. |
| `SPESE_TAILSCALE_USER` | Login ammesso dietro [Tailscale Serve](https://tailscale.com/docs/features/tailscale-serve). Richiede un indirizzo IP di loopback. |

L’istanza serve un solo utente. Senza `SPESE_TAILSCALE_USER` chi raggiunge il server può leggere le finanze. Mantieni il listener su loopback e usa un proxy autenticato per l’accesso remoto. Con Serve, Spese verifica l’intestazione `Tailscale-User-Login`. Anche i processi locali sul server devono essere fidati. Il token rimane sul server. Dopo la rotazione riavvia l’app.

## Come leggere i dati

- **Oggi** calcola il risparmio come entrate ricevute meno uscite fino a oggi. I giroconti sono esclusi. Per ottenere il margine di fine mese, Spese sottrae dal risparmio le uscite stimate da domani. *Come si calcola* mostra gli importi usati e le eventuali esclusioni. Tocca un mese per vedere tutte le uscite del periodo.
- **Spese** confronta la spesa cumulata e le singole categorie fino allo stesso giorno. A fine mese confronta i mesi interi. Lo storico copre dodici mesi. Puoi aprire anche esercenti, spese maggiori e uscite senza categoria.
- **Patrimonio** somma i saldi in euro di attività e passività con il segno restituito da Firefly. La variazione usa il saldo alla fine del mese che precede i 3, 6 o 12 mesi selezionati.
- **Movimenti** filtra per periodo, conto, tipo, categoria, esercente e testo. I totali si riferiscono a tutta la selezione. Ogni pagina mostra al massimo 30 registrazioni. I movimenti suddivisi hanno una riga per voce e un link al gruppo originale in Firefly.

### Come si calcola il margine

Se oggi è il 17, Spese somma le uscite dal 18 a fine mese per ciascuno dei tre mesi precedenti. Prima di prendere la mediana dei tre totali, esclude da ciascun mese le singole spese eccezionali. Il filtro riguarda solo la previsione. Una spesa già sostenuta questo mese riduce sempre il risparmio effettivo.

- **Importi insoliti.** Spese ordina tutte le uscite positive in euro dei tre mesi interi. Con meno di otto uscite mantiene tutti gli importi. Altrimenti considera insoliti gli importi superiori a `Q3 + 1,5 × (Q3 − Q1)`. I quartili Q1 e Q3 sono gli importi al 25% e al 75% della lista, con le posizioni arrotondate per eccesso.
- **Pagamenti ripetuti.** Un importo insolito resta nella stima se in almeno uno degli altri due mesi compare un pagamento simile allo stesso destinatario. Spese confronta gli ID dei destinatari in Firefly e accetta una differenza massima del 20% dell’importo minore. Non serve impostare le ricorrenze in Firefly III. Una bolletta trimestrale o un pagamento senza ID del destinatario può sfuggire al confronto.

Per esempio, tre rate da 800 € restano nella stima. Due versamenti eccezionali di 5.000 € e 8.000 € in mesi diversi possono essere esclusi anche se uno va allo stesso destinatario delle rate. Se dopo il filtro restano 830, 840 e 850 €, la mediana è 840 €. Con 1.500 € risparmiati finora, il margine previsto è **660 €**.

La stima descrive le abitudini di spesa. Non impone un tetto e non anticipa entrate, budget o scadenze. Se in uno dei tre mesi precedenti mancano sia entrate sia uscite in euro, Spese omette la stima. Un’importazione parziale può comunque alterare il confronto. Le altre valute vengono segnalate ed escluse dai totali.

## Aggiornamento

Go legge solo con GET movimenti, conti e categorie di Firefly. Shored conserva in memoria fino a 64 voci per ciascuna delle tre cache. Le viste riusano le stesse letture e le richieste simultanee per la stessa chiave condividono il caricamento.

| Dati | Validità | Età massima in caso di errore |
| --- | --- | --- |
| Mese corrente | 5 minuti | 24 ore |
| Mesi chiusi | 6 ore | 72 ore |
| Categorie | 1 ora | 24 ore |

Il browser ricontrolla la vista ogni minuto. Il pulsante di aggiornamento forza una nuova lettura delle risorse della vista. Un avviso segnala l’uso di una copia precedente. Senza una copia utilizzabile, una risposta 503 consente di riprovare. Un riavvio svuota le cache. La dashboard non apre il vecchio database SQLite e non esegue migrazioni o sincronizzazioni con Google Sheets.

Il contratto delle quattro viste è disponibile in [OpenAPI](internal/dashboard/openapi.yaml) e su `GET /api/v1/openapi.yaml`. `/healthz` e `/readyz` verificano il processo. `make smoke-local` interroga anche le quattro viste senza stampare importi.

## Sviluppo e verifica

Con Node 24, dalla radice della repo esegui

```sh
make frontend-install
make build
make test
make lint
(cd frontend && npx playwright install chromium webkit)
make test-e2e
```

Vite aggiorna gli asset versionati in `web/dist`. Playwright avvia la demo sulla porta 8085, verifica WebKit e Chromium da 320 a 390 px e salva schermate sintetiche in `tmp/screenshots`. Per usare un checkout locale di Shored puoi impostare un workspace Go con `go work init . ../shored`. Le build di rilascio usano la versione fissata in `go.mod`.

La CI pubblica verifica la SPA e i pacchetti Go indipendenti da Shored. I push su main eseguono anche i test integrati se è configurato `SHORED_TOKEN`, con sola lettura dei contenuti della repo privata. Il workflow disabilita la cache Go e non pubblica sorgenti privati.

## Distribuzione

Su Linux con Docker Compose, configura `.env` indicando il percorso del token e gli ID numerici di un utente non privilegiato che possa leggerlo (`SPESE_UID`, `SPESE_GID`). Il container usa la rete host, ascolta su loopback e monta il token in sola lettura.

```sh
make linux
docker compose up -d --build
```

`make linux` incorpora l’attuale `web/dist`. Per distribuire su un’altra macchina della stessa architettura bastano `bin/spese-linux`, `Dockerfile`, `.dockerignore` e `docker-compose.yml`. Configura token e ambiente direttamente sulla destinazione. Il contesto di build include solo il binario. Per pubblicare sulla rete privata imposta prima `SPESE_TAILSCALE_USER` e configura Serve verso il listener.

`nix develop` apre la shell di sviluppo. `make nix-build` e `make nix-docker` preparano le dipendenze in una directory temporanea con `go mod vendor` prima della build isolata. Lo store Nix locale conterrà i sorgenti del modulo privato. Evita cache Nix pubbliche. Il modulo NixOS riceve il pacchetto costruito e il percorso del token tramite `services.spese.package` e `services.spese.tokenFile`.
