# ⚡ Gestor Espectro Pro - Ecosistema G-CORE

![Go Version](https://img.shields.io/badge/Go-1.20+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/Licencia-MIT-green)
![Status](https://img.shields.io/badge/Estado-Producci%C3%B3n-blueviolet)

Una Interfaz de Línea de Comandos (CLI) de alta disponibilidad, desarrollada nativamente en Go. Su propósito fundamental es centralizar, automatizar y blindar el flujo de control de versiones (Git) en entornos de desarrollo locales complejos.

Esta herramienta actúa como el componente emisor del ecosistema automatizado **G-CORE SYSTEM**, integrando tu código local directamente con herramientas como n8n y bases de datos PostgreSQL.

## 🚀 Capacidades Principales

* **Mapeo Dinámico de Disco:** Escaneo en tiempo real de tus proyectos sin configuraciones estáticas.
* **Escudo Anti-Errores de Bóveda:** Bloquea commits vacíos para evitar corromper tu historial de Git.
* **Aislamiento de Entorno (Git Clean):** Limpieza profunda de archivos no rastreados con confirmación de seguridad.
* **Compresión Inteligente (ZIP):** Genera copias de seguridad limpias exportando tu código puro, ignorando automáticamente carpetas pesadas como `.git`, `node_modules` o `vendor`.
* **Pulsar de Red G-CORE (Webhooks):** Notifica automáticamente a tu servidor n8n con un payload estructurado en JSON cada vez que aseguras una fase estable de tu código.

## ⚙️ Instalación y Uso

1. Descarga el ejecutable `GestorEspectro_Release.exe` desde la sección de **Releases**.
2. Colócalo en tu escritorio o en la carpeta raíz de tus proyectos.
3. Al abrirlo por primera vez, generará un archivo `config_espectro.json`.
4. Abre ese archivo `.json` y edita la ruta base donde guardas tus proyectos y la URL de tu webhook de n8n.

## 🛡️ Seguridad e Integridad (Grado Militar)

Para garantizar que el ejecutable descargado no ha sido alterado, verifica la integridad del archivo utilizando la matriz criptográfica SHA-256:

**Firma SHA-256 Original:**
`BC0356A7FD1334D57BE8CBF16F5857C0102B330736D718FF1840839F5814EA63`

*Para verificarlo en tu máquina Windows, abre PowerShell y ejecuta:*
`Get-FileHash .\GestorEspectro_Release.exe -Algorithm SHA256`

---
*Desarrollado y diseñado por Luis González para el ecosistema automatizado G-CORE.*
