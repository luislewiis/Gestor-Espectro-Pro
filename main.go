package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time" // Nueva librería oficial para manejar los segundos
)

// Estructura del archivo de configuración (Expandida)
type Config struct {
	BaseDir    string `json:"base_dir"`
	WebhookURL string `json:"webhook_url"`
}

var baseDir string
var webhookURL string

// Colores ANSI nativos para la terminal
const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Cyan   = "\033[36m"
)

func main() {
	// 0. Chequeo vital de dependencias
	verificarDependencias()
	
	// 1. Cargar configuración externa
	cargarConfiguracion()

	reader := bufio.NewReader(os.Stdin)

	// 1. Selección de proyecto activo
	projectPath, projectName := selectProject(reader)

	for {
		// Chequeos automáticos de salud del proyecto
		hasGit := checkGitInitialized(projectPath)
		branchName := "Ninguna"
		cambiosSueltos := false

		if hasGit {
			branchName = getBranchName(projectPath)
			cambiosSueltos = tieneCambiosSinGuardar(projectPath)
		}

		// Encabezado dinámico
		fmt.Println(Blue + "\n=============================================" + Reset)
		fmt.Printf("   GESTOR ESPECTRO v2.0 - Proyecto: %s%s%s\n", Cyan, strings.ToUpper(projectName), Reset)
		fmt.Printf("   Rama activa: %s[%s]%s\n", Green, branchName, Reset)
		fmt.Println(Blue + "=============================================" + Reset)

		if !hasGit {
			fmt.Println(Yellow + " 🚨 ALERTA: Git NO está inicializado en este proyecto." + Reset)
		} else if cambiosSueltos {
			fmt.Println(Red + " 🚨 ¡PILAS, MANO! Tienes cambios modificados SIN GUARDAR." + Reset)
		} else {
			fmt.Println(Green + " ✅ Entorno seguro. Árbol de trabajo limpio." + Reset)
		}
		fmt.Println(Blue + "---------------------------------------------" + Reset)

		// Menú de opciones COMPLETO (Fases 1, 2 y 3 integradas)
		fmt.Println("1. Guardar Fase Actual (Add + Commit)")
		fmt.Println("2. Ver Bitácora de Versiones (Git Log)")
		fmt.Println("3. Ver Estado de Archivos (Git Status)")
		fmt.Println("4. Ver qué cambió la IA antes de guardar (Git Diff)")
		if !hasGit {
			fmt.Println(Yellow + "5. Inicializar Git en este proyecto ahora" + Reset)
		} else {
			fmt.Println("5. Crear / Cambiar de Rama (Branch)")
		}
		fmt.Println("6. Generar archivo .gitignore básico")
		fmt.Println("7. Abrir proyecto en el Editor (Code/Antigravity)")
		fmt.Println("8. Deshacer ÚLTIMO commit (Control Z)")
		fmt.Println("9. Limpiar basura/archivos NO registrados (Git Clean)")
		fmt.Println("10. Corregir texto del ÚLTIMO commit (Git Amend)")
		fmt.Println("11. Exportar proyecto a ZIP (Copia limpia sin Git)")
		fmt.Println("12. Generar CHANGELOG.md (Historial completo)")
		fmt.Println("13. Notificar a n8n / G-CORE (Enviar alerta de fase)")
		fmt.Println(Red + "14. BORRAR este proyecto/carpeta de pruebas" + Reset)
		fmt.Println("15. Cambiar de Proyecto")
		fmt.Println("16. Salir")
		fmt.Println(Blue + "=============================================" + Reset)
		fmt.Print("Selecciona una opción (1-16): ")

		opcionStr, _ := reader.ReadString('\n')
		opcionStr = strings.TrimSpace(opcionStr)
		opcion, _ := strconv.Atoi(opcionStr)

		switch opcion {
		case 1:
			if !hasGit {
				fmt.Println(Red + "⚠️ Debes inicializar Git (Opción 5) antes de guardar." + Reset)
			} else if !cambiosSueltos {
				// El escudo Anti-Errores
				fmt.Println(Yellow + "⚠️ Todo está limpio. No has modificado ningún código para guardar." + Reset)
			} else {
				guardarFase(reader, projectPath)
			}
		case 2:
			fmt.Println(Cyan + "\n--- ÚLTIMOS 10 COMMITS ---" + Reset)
			runCommand(projectPath, "git", "log", "--oneline", "-n", "10")
		case 3:
			fmt.Println(Cyan + "\n--- ESTADO ACTUAL ---" + Reset)
			runCommand(projectPath, "git", "status", "-s")
		case 4:
			fmt.Println(Cyan + "\n--- DIFF ---" + Reset)
			runCommand(projectPath, "git", "diff")
		case 5:
			if !hasGit {
				runCommand(projectPath, "git", "init")
				fmt.Println(Green + "✅ ¡Git activado!" + Reset)
			} else {
				gestionarRamas(reader, projectPath)
			}
		case 6:
			generarGitignore(projectPath)
		case 7:
			abrirEnEditor(projectPath)
		case 8:
			deshacerUltimoCommit(reader, projectPath)
		case 9:
			limpiarBasura(reader, projectPath)
		case 10:
			corregirUltimoCommit(reader, projectPath)
		case 11:
			exportarAZip(projectPath, projectName)
		case 12:
			generarChangelog(projectPath)
		case 13:
			notificarWebhook(projectPath, projectName)
		case 14:
			if borrarProyecto(reader, projectPath, projectName) {
				projectPath, projectName = selectProject(reader)
			}
		case 15:
			projectPath, projectName = selectProject(reader)
		case 16:
			fmt.Println(Green + "\n¡Saliendo del Gestor Espectro! Sistema G-CORE Desconectado." + Reset)
			// MEJORA UX: Pequeña pausa para que el usuario pueda leer antes de que la ventana muera
			fmt.Println("Presiona Enter para cerrar la ventana...")
			reader.ReadString('\n')
			return
		default:
			fmt.Println(Red + "⚠️ Opción inválida. Elige del 1 al 16." + Reset)
		}
	}
}

// --- FASE 4: CARGA DE CONFIGURACIÓN ---
func cargarConfiguracion() {
	configFile := "config_espectro.json"
	
	if _, err := os.Stat(configFile); err == nil {
		data, err := os.ReadFile(configFile)
		if err == nil {
			var cfg Config
			if err := json.Unmarshal(data, &cfg); err != nil {
				fmt.Println(Red + "❌ ERROR CRÍTICO: El config_espectro.json tiene un error de formato." + Reset)
				bufio.NewReader(os.Stdin).ReadString('\n')
				os.Exit(1)
			}
			baseDir = cfg.BaseDir
			webhookURL = cfg.WebhookURL
			
			// Si el JSON es viejo y no tiene la URL, la agregamos y REESCRIBIMOS el archivo
			if webhookURL == "" {
				webhookURL = "http://localhost:5678/webhook/espectro"
				cfg.WebhookURL = webhookURL
				dataToSave, _ := json.MarshalIndent(cfg, "", "  ")
				os.WriteFile(configFile, dataToSave, 0644)
				fmt.Println(Yellow + "⚙️ Archivo config_espectro.json actualizado con la nueva estructura G-CORE." + Reset)
			}
			return
		}
	}

	// Si no existe, lo crea con valores por defecto
	defaultDir := `C:\Users\ADMIN\Desktop\mis proyectos`
	defaultWebhook := "http://localhost:5678/webhook/espectro"
	
	cfg := Config{BaseDir: defaultDir, WebhookURL: defaultWebhook}
	data, _ := json.MarshalIndent(cfg, "", "  ")
	os.WriteFile(configFile, data, 0644)
	
	baseDir = defaultDir
	webhookURL = defaultWebhook
}

// --- FUNCIONES NÚCLEO ---
func selectProject(reader *bufio.Reader) (string, string) {
	for {
		fmt.Println(Blue + "\n=============================================" + Reset)
		fmt.Printf("       SELECCIONA EL PROYECTO (%s)\n", baseDir)
		fmt.Println(Blue + "=============================================" + Reset)

		files, err := os.ReadDir(baseDir)
		if err != nil {
			// BUG FIX: No cerramos de golpe. Explicamos el problema y pausamos.
			fmt.Printf(Red+"❌ ¡Ruta no encontrada!\nNo se pudo acceder a: %s\n"+Reset, baseDir)
			fmt.Println(Yellow + "👉 Abre el archivo 'config_espectro.json' con el bloc de notas, coloca la ruta correcta donde guardas tus proyectos y vuelve a abrir este programa." + Reset)
			fmt.Println("\nPresiona Enter para salir...")
			reader.ReadString('\n')
			os.Exit(1)
		}

		var carpetas []string
		idx := 1
		for _, file := range files {
			if file.IsDir() {
				carpetas = append(carpetas, file.Name())
				fmt.Printf("%s%d.%s %s\n", Cyan, idx, Reset, file.Name())
				idx++
			}
		}

		if len(carpetas) == 0 {
			fmt.Println(Red + "❌ No hay proyectos en la carpeta." + Reset)
			fmt.Println(Yellow + "👉 Crea al menos una carpeta de proyecto dentro de tu ruta base para empezar a trabajar." + Reset)
			fmt.Println("\nPresiona Enter para salir...")
			reader.ReadString('\n') // Pausa el programa para que puedas leer
			os.Exit(1)
		}

		fmt.Print("Elige el número de tu proyecto: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		choice, err := strconv.Atoi(input)

		if err == nil && choice > 0 && choice <= len(carpetas) {
			targetFolder := carpetas[choice-1]
			return filepath.Join(baseDir, targetFolder), targetFolder
		}
		fmt.Println(Red + "⚠️ Selección inválida." + Reset)
	}
}

func guardarFase(reader *bufio.Reader, path string) {
	fmt.Print("\nIntroduce el nombre de la Fase o cambio: ")
	mensaje, _ := reader.ReadString('\n')
	mensaje = strings.TrimSpace(mensaje)
	if mensaje == "" { return }
	if runCommand(path, "git", "add", ".") {
		if runCommand(path, "git", "commit", "-m", "Fase: "+mensaje) {
			fmt.Println(Green + "✅ ¡Fase guardada con éxito!" + Reset)
		}
	}
}

func gestionarRamas(reader *bufio.Reader, path string) {
	fmt.Println("\n1. Crear rama | 2. Cambiar de rama")
	fmt.Print("Selecciona: ")
	opc, _ := reader.ReadString('\n')
	if strings.TrimSpace(opc) == "1" {
		fmt.Print("Nombre de nueva rama: ")
		nombre, _ := reader.ReadString('\n')
		nombre = strings.ReplaceAll(strings.TrimSpace(nombre), " ", "-")
		if nombre != "" { runCommand(path, "git", "checkout", "-b", "fase-"+nombre) }
	} else if strings.TrimSpace(opc) == "2" {
		runCommand(path, "git", "branch")
		fmt.Print("\nSaltar a la rama: ")
		nombre, _ := reader.ReadString('\n')
		if strings.TrimSpace(nombre) != "" { runCommand(path, "git", "checkout", strings.TrimSpace(nombre)) }
	}
}

func borrarProyecto(reader *bufio.Reader, path string, name string) bool {
	fmt.Printf(Red+"\n🚨 ¿Borrar %s por completo? (s/n): "+Reset, name)
	conf1, _ := reader.ReadString('\n')
	if strings.ToLower(strings.TrimSpace(conf1)) != "s" { return false }
	
	fmt.Printf(Yellow+"⚠️ Confirma escribiendo [%s]: "+Reset, name)
	conf2, _ := reader.ReadString('\n')
	if strings.TrimSpace(conf2) != name { return false }
	
	// BUG FIX: Verificamos si Windows realmente nos deja borrarlo
	err := os.RemoveAll(path)
	if err != nil {
		fmt.Printf(Red+"❌ Error: Windows no permitió borrar la carpeta. Cierra Antigravity u otros programas que la estén usando.\nDetalle técnico: %v\n"+Reset, err)
		return false
	}
	
	fmt.Println(Green + "🔥 Archivo borrado del mapa de forma definitiva." + Reset)
	return true
}

// --- FUNCIONES FASE 1 ---
func generarGitignore(path string) {
	ignorePath := filepath.Join(path, ".gitignore")
	if _, err := os.Stat(ignorePath); err == nil {
		fmt.Println(Yellow + "⚠️ El .gitignore ya existe." + Reset)
		return
	}
	contenido := "*.exe\n*.exe~\n*.dll\n.env\n*.log\nnode_modules/\n"
	os.WriteFile(ignorePath, []byte(contenido), 0644)
	fmt.Println(Green + "✅ Archivo .gitignore generado." + Reset)
}

func abrirEnEditor(path string) {
	fmt.Println(Cyan + "Abriendo editor..." + Reset)
	cmd := exec.Command("cmd", "/c", "code", ".")
	cmd.Dir = path
	cmd.Start()
}

func deshacerUltimoCommit(reader *bufio.Reader, path string) {
	fmt.Print(Yellow + "⚠️ ¿Deshacer último commit sin borrar archivos? (s/n): " + Reset)
	conf, _ := reader.ReadString('\n')
	if strings.ToLower(strings.TrimSpace(conf)) == "s" {
		runCommand(path, "git", "reset", "--soft", "HEAD~1")
		fmt.Println(Green + "✅ Commit anulado." + Reset)
	}
}

// --- FUNCIONES FASE 2 ---
func limpiarBasura(reader *bufio.Reader, path string) {
	fmt.Print(Yellow + "🧹 ¿Borrar archivos NO registrados en Git? (s/n): " + Reset)
	conf, _ := reader.ReadString('\n')
	if strings.ToLower(strings.TrimSpace(conf)) == "s" {
		runCommand(path, "git", "clean", "-fd")
		fmt.Println(Green + "✅ Entorno limpio." + Reset)
	}
}

func corregirUltimoCommit(reader *bufio.Reader, path string) {
	fmt.Print("\n📝 NUEVO mensaje para el último commit: ")
	msg, _ := reader.ReadString('\n')
	if strings.TrimSpace(msg) != "" {
		runCommand(path, "git", "commit", "--amend", "-m", "Fase: "+strings.TrimSpace(msg))
		fmt.Println(Green + "✅ Bitácora corregida." + Reset)
	}
}

func exportarAZip(path string, projectName string) {
	desktopPath := filepath.Dir(baseDir)
	zipName := filepath.Join(desktopPath, projectName+"_CopiaLimpia.zip")
	outFile, _ := os.Create(zipName)
	defer outFile.Close()
	w := zip.NewWriter(outFile)
	defer w.Close()

	fmt.Println(Cyan + "\nEmpaquetando código fuente puro..." + Reset)

	filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
		if err != nil { return nil }
		
		// BUG FIX: Filtro expandido para ignorar Git y carpetas pesadas de dependencias
		rutaLower := strings.ToLower(filePath)
		if strings.Contains(rutaLower, `\.git`) || strings.Contains(rutaLower, `/.git`) || 
		   strings.Contains(rutaLower, `\node_modules`) || strings.Contains(rutaLower, `/node_modules`) ||
		   strings.Contains(rutaLower, `\vendor`) || strings.Contains(rutaLower, `/vendor`) {
			return nil
		}
		
		if info.IsDir() { return nil }

		relPath, _ := filepath.Rel(path, filePath)
		f, _ := w.Create(relPath)
		in, _ := os.Open(filePath)
		defer in.Close()
		io.Copy(f, in)
		return nil
	})
	fmt.Printf(Green+"📦 Proyecto exportado en tu escritorio: %s_CopiaLimpia.zip\n"+Reset, projectName)
}

// --- FUNCIONES FASE 3 ---
func generarChangelog(path string) {
	cmd := exec.Command("git", "log", "--pretty=format:- %s (%ad)", "--date=short")
	cmd.Dir = path
	out, _ := cmd.Output()
	os.WriteFile(filepath.Join(path, "CHANGELOG.md"), []byte("# Historial\n\n"+string(out)), 0644)
	fmt.Println(Green + "✅ CHANGELOG.md generado." + Reset)
}

func notificarWebhook(path string, projectName string) {
	cmd := exec.Command("git", "log", "-1", "--pretty=format:%s")
	cmd.Dir = path
	out, _ := cmd.Output()
	
	payload := map[string]string{
		"proyecto": projectName, 
		"mensaje": string(out), 
		"estado": "Fase guardada", 
		"autor": "Gestor Espectro",
	}
	jsonPayload, _ := json.Marshal(payload)
	
	fmt.Printf(Cyan+"Enviando paquete a: %s ...\n"+Reset, webhookURL)
	
	// Uso correcto y elegante de la librería Time
	clienteHTTP := &http.Client{
		Timeout: 5 * time.Second, 
	}
	
	req, _ := http.NewRequest("POST", webhookURL, bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := clienteHTTP.Do(req)
	
	if err != nil {
		fmt.Printf(Red+"❌ Error: n8n no responde o está apagado.\nDetalle: %v\n"+Reset, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode <= 299 {
		fmt.Println(Green + "✅ ¡Ping enviado! n8n recibió la alerta." + Reset)
	} else {
		fmt.Println(Red + "❌ Error al conectar con el Webhook." + Reset)
	}
}

// --- UTILS ---
func checkGitInitialized(path string) bool {
	_, err := os.Stat(filepath.Join(path, ".git"))
	return !os.IsNotExist(err)
}
func getBranchName(path string) string {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	cmd.Dir = path
	out, _ := cmd.Output()
	return strings.TrimSpace(string(out))
}
func tieneCambiosSinGuardar(path string) bool {
	cmd := exec.Command("git", "status", "--porcelain")
	cmd.Dir = path
	out, _ := cmd.Output()
	return len(out) > 0
}
func runCommand(dir string, name string, args ...string) bool {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run() == nil
}

func verificarDependencias() {
	cmd := exec.Command("git", "--version")
	if err := cmd.Run(); err != nil {
		fmt.Println(Red + "❌ ERROR CRÍTICO DE SISTEMA: No se encontró 'Git' instalado en esta computadora." + Reset)
		fmt.Println(Yellow + "👉 El Gestor Espectro necesita que Git esté instalado para funcionar." + Reset)
		fmt.Println("Descárgalo aquí: https://git-scm.com/downloads\n")
		fmt.Println("Presiona Enter para salir...")
		bufio.NewReader(os.Stdin).ReadString('\n')
		os.Exit(1)
	}
}