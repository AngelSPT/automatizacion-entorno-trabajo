package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// --- CONFIGURACIÓN ---

type App struct {
	Name string `json:"name"`
	Exec string `json:"exec"`
}

type Config struct {
	MasterPaths  []string `json:"master_paths"`
	FixedApps    []App    `json:"fixed_apps"`
	DelaySeconds int      `json:"delay_seconds"`
}

func LoadConfig() Config {
	file, err := os.Open("config.json")
	if err != nil {
		log.Fatalf("Error abriendo config.json: %v", err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		log.Fatalf("Error leyendo config.json: %v", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		log.Fatalf("Error parseando config.json: %v", err)
	}
	return config
}

// --- DESCUBRIMIENTO ---

type Item struct {
	title, desc string
	path        string
	isApp       bool
	selected    bool
	wslDistro   string // Para traducir correctamente a VS Code Remote
}

func (i Item) Title() string       { return i.title }
func (i Item) Description() string { return i.desc }
func (i Item) FilterValue() string { return i.title }

func DiscoverEnvironments(config Config) []list.Item {
	var items []list.Item

	for _, root := range config.MasterPaths {
		// Detección de WSL: \\wsl$\Ubuntu o \\wsl.localhost\Ubuntu
		isWSL := strings.HasPrefix(root, "\\\\wsl")
		distro := ""
		if isWSL {
			parts := strings.Split(strings.TrimPrefix(root, "\\\\"), "\\")
			if len(parts) > 1 {
				distro = parts[1]
			}
		}

		files, err := os.ReadDir(root)
		if err != nil {
			fmt.Printf("Error leyendo %s: %v\n", root, err)
			continue
		}

		for _, f := range files {
			if f.IsDir() && !strings.HasPrefix(f.Name(), ".") {
				fullPath := filepath.Join(root, f.Name())
				desc := "Carpeta en Windows"
				if isWSL {
					desc = fmt.Sprintf("Entorno Linux (%s)", distro)
				}
				items = append(items, Item{
					title:     f.Name(),
					desc:      desc,
					path:      fullPath,
					isApp:     false,
					wslDistro: distro,
				})
			}
		}
	}

	for _, app := range config.FixedApps {
		items = append(items, Item{
			title: "[APP] " + app.Name,
			desc:  "Ejecutar comando: " + app.Exec,
			path:  app.Exec,
			isApp: true,
		})
	}

	return items
}

// --- DELEGADO DE LISTA (Solución Error 2: Fix Visual Bugs) ---

type itemDelegate struct{}

func (d itemDelegate) Height() int                               { return 2 }
func (d itemDelegate) Spacing() int                              { return 1 }
func (d itemDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd { return nil }
func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(Item)
	if !ok {
		return
	}

	// Estilos deterministas
	titleStyle := lipgloss.NewStyle().PaddingLeft(2)
	descStyle := lipgloss.NewStyle().PaddingLeft(2).Faint(true)
	selectionMark := "  "

	if index == m.Index() {
		titleStyle = titleStyle.Foreground(lipgloss.Color("212")).Bold(true)
		descStyle = descStyle.Foreground(lipgloss.Color("212")).Faint(false)
		selectionMark = "> "
	}

	checkbox := "[ ]"
	if i.selected {
		checkbox = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Render("[X]")
	}

	fmt.Fprintf(w, "%s %s %s\n%s%s", 
		selectionMark, checkbox, titleStyle.Render(i.title), 
		strings.Repeat(" ", 6), descStyle.Render(i.desc))
}

// --- MODELO TUI ---

type model struct {
	list     list.Model
	config   Config
	quitting bool
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case " ":
			i := m.list.Index()
			items := m.list.Items()
			item := items[i].(Item)
			item.selected = !item.selected
			items[i] = item
			m.list.SetItems(items)
			return m, nil
		case "enter":
			m.quitting = true
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		h, v := msg.Height, msg.Width
		m.list.SetSize(v, h-4)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) View() string {
	if m.quitting {
		return "\n  ¡Lanzando entornos! Que tengas un excelente día de trabajo.\n"
	}
	return "\n  " + lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true).Render("WORKSTATION BOOTSTRAPPER v1.1") + "\n\n" + m.list.View()
}

// --- ORQUESTADOR DE LANZAMIENTO (Solución Error 1 y 3) ---

func (m model) ExecuteLaunch() {
	fmt.Println("\n🚀 Lanzando procesos secuencialmente...")

	for _, listItem := range m.list.Items() {
		item := listItem.(Item)
		if !item.selected {
			continue
		}

		fmt.Printf("➜ Iniciando: %s...\n", item.title)

		var cmd *exec.Cmd
		if item.isApp {
			// Manejo mejorado de comandos Windows (Apps y Protocolos)
			cmd = exec.Command("cmd", "/C", item.path)
		} else {
			// Solución Error 1: Abrir VS Code en modo WSL Remote
			if item.wslDistro != "" {
				linuxPath := item.path
				// Limpiar prefijo UNC de WSL para obtener ruta Linux nativa
				prefix := fmt.Sprintf("\\\\wsl$\\%s", item.wslDistro)
				if !strings.HasPrefix(linuxPath, prefix) {
					prefix = fmt.Sprintf("\\\\wsl.localhost\\%s", item.wslDistro)
				}
				linuxPath = strings.TrimPrefix(linuxPath, prefix)
				linuxPath = strings.ReplaceAll(linuxPath, "\\", "/")
				
				// Comando: code --remote wsl+<distro> <ruta_linux>
				cmd = exec.Command("cmd", "/C", "code", "--remote", fmt.Sprintf("wsl+%s", item.wslDistro), linuxPath)
			} else {
				// Carpeta normal en Windows
				cmd = exec.Command("cmd", "/C", "code", item.path)
			}
		}

		_ = cmd.Start()
		time.Sleep(time.Duration(m.config.DelaySeconds) * time.Second)
	}
}

func main() {
	config := LoadConfig()
	items := DiscoverEnvironments(config)

	l := list.New(items, itemDelegate{}, 0, 0)
	l.Title = "Selecciona proyectos y apps (Espacio p/ elegir, Enter p/ lanzar)"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.Styles.Title = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)

	m := model{
		list:   l,
		config: config,
	}

	p := tea.NewProgram(m, tea.WithAltScreen())

	finalModel, err := p.Run()
	if err != nil {
		fmt.Printf("Error fatal: %v", err)
		os.Exit(1)
	}

	// Ejecutar lanzamiento DESPUÉS de cerrar la TUI para evitar conflictos de salida
	finalModel.(model).ExecuteLaunch()
}
