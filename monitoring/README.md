# Monitoring

Outil de surveillance pour anticiper et intervenir sur d'éventuelles défaillances lors de directs ainsi que sur des réglages lumières.

![Screenshot](./screenshot.png)

## Fonctionnalités

-   **Prévisualisation en direct** : Affiche un flux NDI en direct.
-   **Vectorscope** : Affiche un vecteurscope en temps réel pour analyser la chrominance de l'image.
-   **Waveform** : Affiche un waveform en temps réel pour analyser la luminance de l'image.
-   **Healthcheck** : Affiche des indicateurs permettant d'identifier des problèmes de diffusion sur OBS.
-   **Horloge** : Affiche une horloge en temps réel.
-   **Statistiques** : Affiche des statistiques sur la diffusion.

## Pré-requis

-   **NDI Runtime** : Le runtime NDI est nécessaire pour utiliser les fonctions de prévisualisation en direct et d'analyse de l'image.
    -   Linux : [Télécharger le runtime NDI](http://ndi.link/NDIRedistV6)
    -   MacOS : [Télécharger le runtime NDI](http://ndi.link/NDIRedistV6Apple) (non supporté pour le moment, si vous souhaitez l'utiliser ouvrez une issue)
    -   Windows : [Télécharger le runtime NDI](https://downloads.ndi.tv/SDK/NDI_SDK_Linux/Install_NDI_SDK_v6_Linux.tar.gz)
-   **OBS** : Le logiciel de diffusion OBS est nécessaire pour utiliser les fonctions de surveillance de la diffusion.
-   **OBS Websocket** : Présent par défaut dans les dernières versions d'OBS, il est nécessaire de l'activer dans les paramètres d'OBS (désactiver l'authentification sinon le programme ne pourra pas se connecter à OBS)

### Développement

Sur Linux vous aurez besoin d'installer les dépendances suivantes :

```bash
sudo apt install libc6-dev libgl1-mesa-dev libxcursor-dev libxi-dev libxinerama-dev libxrandr-dev libxxf86vm-dev libasound2-dev pkg-config
```

## Compilation

```bash
go build main.go
```

## Lancement

Vous pouvez lancer le programme compilé en utilisant la commande suivante :

```bash
./main
```

ou en utilisant **Go** sans compilation :

```bash
go run main.go
```
