# 🚀 Workstation Bootstrapper

Tu orquestador personal de entornos de trabajo para Windows 11.

## 🛠️ Requisitos Previos

Para compilar este proyecto, necesitas tener instalado **Go** en tu Windows:
1. Descarga el instalador oficial desde: [golang.org/dl](https://golang.org/dl/)
2. Ejecuta el instalador y sigue las instrucciones.
3. Verifica la instalación abriendo una terminal (`cmd` o `PowerShell`) y escribiendo: `go version`.

## 📦 Instalación y Compilación

1. Abre una terminal en la carpeta `src/` de este proyecto.
2. Descarga las librerías necesarias ejecutando:
   ```bash
   go mod tidy
   ```
3. Compila el archivo ejecutable:
   ```bash
   go build -o WorkstationLauncher.exe
   ```

## ⚙️ Configuración (`config.json`)

El archivo `config.json` debe estar en la misma carpeta que el ejecutable.

```json
{
  "master_paths": [
    "C:/PROYECTOS",
    "\\\\wsl$\\Ubuntu\\home\\angel\\proyectos"
  ],
  "fixed_apps": [
    {
      "name": "Google Chrome",
      "exec": "start chrome"
    },
    {
      "name": "Microsoft Teams",
      "exec": "start msteams"
    }
  ],
  "delay_seconds": 3
}
```

- **`master_paths`**: Rutas donde guardas tus proyectos. El programa escaneará las subcarpetas automáticamente.
- **`fixed_apps`**: Aplicaciones que quieres tener como opción fija.
- **`delay_seconds`**: Segundos de espera entre cada lanzamiento para no saturar la PC.

## 🚀 Cómo usarlo

1. Ejecuta `WorkstationLauncher.exe`.
2. Usa las **flechas** para navegar por la lista.
3. Presiona **Espacio** para seleccionar/deseleccionar los entornos o apps que quieres abrir.
4. Presiona **Enter** para lanzarlos todos secuencialmente.
5. Presiona **Q** o **Ctrl+C** para salir sin hacer nada.

## 🏠 Acceso Directo en Windows 11

Para que aparezca en tu inicio o escritorio:
1. Haz clic derecho sobre `WorkstationLauncher.exe` -> **Mostrar más opciones** -> **Crear acceso directo**.
2. Mueve ese acceso directo a tu Escritorio.
3. Para el Inicio: Clic derecho sobre el acceso directo -> **Anclar al inicio**.

---
*Desarrollado por tu Principal Tech Lead.*
