# Lab de démonstration (manifest)

- OS cible : Windows 10 22H2 build 19045.xxxx (snapshot "clean+AV")
- AV : Microsoft Defender, signatures à jour au JJ/MM/AAAA du snapshot
- Hyperviseur : VirtualBox 7.x / Hyper-V — préciser
- Réseau : host-only 10.0.2.0/24 ; agent=10.0.2.15 ; C2=10.0.2.5:8443
- Restauration : `make lab-restore` → déroule la procédure du snapshot X
- Sources ISO/patchs : <URLs> — hashes SHA-256 : <...>
