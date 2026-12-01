# Virology C2 demo en Go

Ce module remplace les scripts Python par quatre commandes Go. Le démonstrateur conserve une liste blanche de trois commandes, des capacités uniquement synthétiques, le tableau de bord, le kill switch et l'option TLS. Tous les sockets sont fixes sur `127.0.0.1`; aucun paramètre ne permet de les exposer sur un autre hôte.

## Prérequis

- Go 1.21 ou version ultérieure
- Node.js 20.19 ou version ultérieure et npm

## Tableau de bord

Depuis le dossier `c2/frontend`, installer les dépendances et compiler le front React :

```powershell
npm install
npm run build
```

Puis, depuis le dossier `c2`, lancer le serveur :

```powershell
go run ./cmd/server
```

Dans un autre terminal :

```powershell
go run ./cmd/agent
```

Ouvrir `http://127.0.0.1:8080`. L'agent ne traite que `status`, `heartbeat` et `get_demo_log`. Le tableau de bord peut aussi générer des événements synthétiques, sans exécuter de commande système.

Pour le développement du front, lancer le serveur Go, puis `npm run dev` depuis `c2/frontend`. Vite sert l'interface sur `http://127.0.0.1:5173` et transmet les appels API au serveur Go.

## Structure du front React

- `frontend/src/app/` : assemblage de l'application et navigation.
- `frontend/src/components/` : composants réutilisables.
- `frontend/src/features/dashboard/` : API, état, commandes et simulations.
- `frontend/src/features/dashboard/fixtures/commands/` : exemples JSON fictifs affichés après chaque simulation.
- `frontend/src/styles/` : styles globaux, responsive et accessibilité.
- `internal/controller/web/dist/` : bundle généré et embarqué par le serveur Go.

## Démonstration TLS

Depuis le dossier `c2` :

```powershell
go run ./cmd/generate-cert --output-dir certs
go run ./cmd/server --tls --web-port 8443
```

Dans un second terminal :

```powershell
go run ./cmd/agent --tls
```

Ouvrir `https://127.0.0.1:8443`. Le certificat de laboratoire est autosigné et contient uniquement `localhost` et `127.0.0.1`.

## Contrôleur en ligne de commande

Lancer d'abord le contrôleur, puis l'agent :

```powershell
go run ./cmd/controller status
go run ./cmd/agent
```

## Tests

```powershell
go test ./...
```
