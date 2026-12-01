# Données de démonstration

Chaque fichier JSON de `commands/` contient un exemple statique associé à un bouton de simulation.
Le front affiche l'échantillon après la simulation ; les données ne sont ni envoyées à l'agent ni
utilisées pour exécuter une action sur la machine.

| Fichier | Bouton | Exemple affiché |
| --- | --- | --- |
| `keylog.json` | `keylog` | Journal de saisie fictif |
| `rdp.json` | `rdp` | Événement RDP fictif |
| `crack.json` | `crack` | Résultat de test fictif |
| `pth.json` | `pth` | Événement d'authentification fictif |
| `loot.json` | `loot` | Inventaire d'exemples, sans lecture de fichiers |
| `phish.json` | `phish` | Alerte de scénario fictive |
| `propagate.json` | `propagate` | Événement réseau fictif |
| `privesc.json` | `privesc` | Observation de laboratoire fictive |
| `syscall.json` | `syscall` | Trace système fictive |
| `shell.json` | `shell` | Sortie de shell fictive |
| `whatever.json` | `whatever` | Événement personnalisé fictif |

Les alias sont des identifiants d'interface uniquement. Les boutons appellent l'API synthétique
`POST /api/simulate`; ils n'appellent jamais la route de commande de l'agent.
