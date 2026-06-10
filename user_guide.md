# SlothKnight User Guide

**Version 1.0.0** · *A Visual Explorer for Go Codebases*

---

## Table of Contents

1. [What Is SlothKnight?](#1-what-is-slothknight)
2. [Getting Started](#2-getting-started)
3. [The Workspace Layout](#3-the-workspace-layout)
4. [The Graph Canvas — Your Interactive Map](#4-the-graph-canvas--your-interactive-map)
5. [Navigating the Canvas](#5-navigating-the-canvas)
6. [Searching the Codebase](#6-searching-the-codebase)
7. [The Inspector Pane](#7-the-inspector-pane)
8. [Anchor Nodes — Isolating a Flow](#8-anchor-nodes--isolating-a-flow)
9. [Reading Source Code](#9-reading-source-code)
10. [Peeking Into Callees (Inline Code Lens)](#10-peeking-into-callees-inline-code-lens)
11. [The Pop-Out Code Viewer](#11-the-pop-out-code-viewer)
12. [Settings & Configuration](#12-settings--configuration)
13. [Tips & Keyboard Shortcuts](#13-tips--keyboard-shortcuts)
14. [Troubleshooting](#14-troubleshooting)

---

## 1. What Is SlothKnight?

Imagine your Go codebase as a city. Every function is a building, and every time one function calls another, there is a road connecting them. SlothKnight draws that city for you, live, in your browser — so you can walk the streets, zoom into a neighbourhood, and instantly look inside any building.

Whether you are:

- **New to a codebase** and need to understand "who calls what",
- **Debugging an issue** and need to trace how a bad value travels through the system, or
- **Reviewing code** and need to understand the impact of a change —

…SlothKnight gives you an interactive, visual answer in seconds.

> **Important:** SlothKnight is a *read-only* exploration tool. It does not edit your source code. You use it to understand your code, then make changes in your regular editor.

---

## 2. Getting Started

### 2.1 Launch the Application

SlothKnight ships as a single executable file. To start it, open a terminal and run:

```bash
./backend/live-editor -dir /absolute/path/to/your/go/project
```

Replace `/absolute/path/to/your/go/project` with the actual path to the Go project you want to explore.

After a moment, you will see a message saying the server is ready. Open your web browser and navigate to:

```
http://localhost:8080
```

SlothKnight will load and begin analysing your project automatically. The first load may take a few seconds depending on the size of your codebase.

### 2.2 Switch to a Different Project

You do not have to restart SlothKnight to work on a different codebase. See [Section 12 — Settings & Configuration](#12-settings--configuration) to learn how to switch the active project from within the browser.

---

## 3. The Workspace Layout

SlothKnight's interface is divided into five distinct zones, arranged like a professional desktop IDE:

```
┌──────────────────────────────────────────────────────────────────┐
│  [Left Bar] │   [Left Sidebar]  │   [Graph Canvas]   │ [Inspector]│
│             │                   │                    │            │
│  Icons for  │  Search results   │  Your interactive  │ Callers &  │
│  switching  │  or Settings form │  call-graph map    │ Callees of │
│  sidebars   │                   │                    │ selected   │
│             │                   ├────────────────────┤ function   │
│             │                   │   [Code Viewer]    │            │
│             │                   │  Source code panel │            │
└──────────────────────────────────────────────────────────────────┘
```

| Zone | Purpose |
|---|---|
| **Left Activity Bar** | A narrow column of icons. Click them to switch between the Search and Settings sidebars. |
| **Left Sidebar** | Holds either the **Search** panel or the **Settings** panel depending on the icon you clicked. |
| **Graph Canvas** | The main interactive map. This is where you explore your codebase visually. |
| **Inspector Pane** | Appears on the right when a function is selected. Shows its signature, callers, and callees. |
| **Code Viewer** | A horizontally-split panel below the canvas. Shows the source code of the selected function. |

---

## 4. The Graph Canvas — Your Interactive Map

The Graph Canvas is the heart of SlothKnight. Think of it as a living organisation chart for your code.

### 4.1 What Each Shape Means

| Visual Element | What It Represents |
|---|---|
| **Box / Card** | A single function in your code. The top label shows the package name; the larger text is the function name. |
| **Dashed Rectangle** | A package (a folder containing related functions). Packages can be collapsed to hide their contents and reduce clutter. |
| **Arrow (→)** | A call — function A calls function B. The arrow points from caller to callee. |
| **Blue ring / glow** | The currently selected function. |
| **Amber / orange tint** | A function flagged as being "impacted" by a change you are tracing. |
| **Indigo border + "Anchor" badge** | The function set as your Anchor Node (see [Section 8](#8-anchor-nodes--isolating-a-flow)). |

### 4.2 View Modes

SlothKnight offers two complementary views, switchable from the Settings sidebar:

| Mode | What You See | Best For |
|---|---|---|
| **Logic View** | Every function displayed as a flat node. Arrows show all call relationships. | Understanding *how* the code flows — which functions call which. |
| **Architecture View** | Functions are grouped and nested inside their package boxes. | Understanding *how* the codebase is organised into packages. |

### 4.3 Multi-Tab Navigation

Slothknight supports opening **multiple independent canvases** as browser-style tabs at the top of the Graph Canvas. Each tab remembers your:

- Selected node
- Camera position and zoom level
- Which packages are expanded

This lets you keep different "pages" of your investigation open simultaneously and jump between them instantly.

---

## 5. Navigating the Canvas

### 5.1 Mouse Controls

| Action | Result |
|---|---|
| **Scroll Wheel** | Zoom in / out on the canvas. |
| **Click and Drag** (on empty space) | Pan the camera across the canvas. |
| **Click a node** | Select that function; loads details in the Inspector and Code Viewer. |
| **Click a package box header** | Collapse or expand the package to show/hide its functions. |

### 5.2 Keyboard Controls (WASD Panning)

You can also navigate the canvas with your keyboard, which is faster for large graphs:

| Key | Action |
|---|---|
| `W` | Pan camera **Up** |
| `A` | Pan camera **Left** |
| `S` | Pan camera **Down** |
| `D` | Pan camera **Right** |
| `Shift` + `W/A/S/D` | **Sprint** — pan at 3× normal speed |

> **Tip:** If keyboard panning is not responding, click once on the canvas background to give it focus.

### 5.3 Toolbar Controls

A small floating toolbar appears at the bottom of the canvas with quick-action buttons:

| Button | Action |
|---|---|
| **Grid icon** | Reset the layout — re-runs the auto-arrangement algorithm. |
| **Refresh icon** | Reload the graph data from the backend (useful after code changes). |

---

## 6. Searching the Codebase

Click the **magnifying glass icon** on the Left Activity Bar to open the Search sidebar.

1. Type any part of a function name or package name into the search box.
2. Results appear **instantly** as you type (no need to press Enter).
3. Each result shows the function name and its package path.

### Selecting a Result

- **Click a result row** → selects that function on the canvas, pans the camera to it, and loads its details in the Inspector.
- **Click the arrow icon** that appears on hover at the far right of a result row → opens the Code Viewer for that function in a **new browser tab** (pop-out mode).

---

## 7. The Inspector Pane

When you click on any node in the canvas, the **Inspector Pane** appears on the right side of the screen. It contains three sections:

### 7.1 Entity Details

At the top of the Inspector:

- **Package path** — the full package identifier (e.g., `github.com/myorg/myapp/service`).
- **Function name** — displayed prominently in bold.
- **Function Signature** — the exact Go function signature, shown with syntax highlighting.
- **Documentation** — any `//` Go doc comment written directly above the function in the source code. If none exists, you will see *"No documentation comment found."*
- **Concurrency Tags** — coloured badges that flag special concurrent behaviour (e.g., `spawns goroutine`, `uses mutex`). These are automatically detected by the analyser. If none are present, this section is hidden.

### 7.2 Callers List

A scrollable list of every function that **calls** the selected function — i.e., "who starts this task?" Click any entry in the list to jump to that caller and load its details.

### 7.3 Callees List

A scrollable list of every function that the selected function **calls** — i.e., "what does this task trigger next?" Click any entry to jump to that callee.

Each entry in the Callers and Callees lists shows a badge:
- **`F`** — a regular function
- **`I`** — an interface method (can have multiple concrete implementations)

---

## 8. Anchor Nodes — Isolating a Flow

When exploring a large codebase, the graph can contain hundreds of nodes. The **Anchor Node** feature lets you cut through the noise by **focusing the entire canvas on a single function and everything it can reach**.

### How It Works

Think of it like a spotlight: when you set an Anchor, SlothKnight dims or hides everything that is *not* connected to your chosen function, leaving only the relevant execution flow visible.

### Setting an Anchor

1. Click on any node in the canvas to select it.
2. In the **Inspector Pane**, find the **"Set as Anchor"** button in the top-right corner.
3. Click it.

The graph will immediately update: only the selected node and all functions that it calls (directly and transitively) will remain visible. All other nodes become hidden. A blue **"Anchor"** badge appears on the selected node, and a teal banner appears at the top of the canvas confirming the active anchor.

### Clearing an Anchor

You can remove the anchor in two ways:
- Click the **"Clear Anchor"** button in the canvas banner.
- Click the **"Clear Anchor"** button in the Inspector Pane (the same button that said "Set as Anchor").

All hidden nodes will reappear instantly.

> **Tip:** The Anchor state automatically resets when you switch to a different workspace tab or load a new project.

---

## 9. Reading Source Code

When you click a node, the **Code Viewer** panel loads the source code of that function below the graph canvas. This panel uses the same familiar syntax highlighting as a code editor.

### Features of the Code Viewer

- **Line numbers** are shown on the left.
- **Syntax highlighting** uses the same colour theme as your current light or dark mode.
- The viewer scrolls independently so you can read long functions without disrupting the canvas above.

---

## 10. Peeking Into Callees (Inline Code Lens)

Inside the **Code Viewer**, you will notice small **"Peek →"** buttons (styled like code-lens annotations in a professional IDE) that appear above certain function call lines in the source.

These buttons allow you to **expand the source code of a callee inline**, without leaving the current view or losing your place.

### How to Use Peek

1. In the Code Viewer, find a line that calls another function.
2. Click the **`Peek → FunctionName`** button above that line.
3. An inline expansion panel opens below the button, showing the full source of the called function — with its *own* Peek buttons, allowing you to keep drilling down.

You can open **multiple Peek panels simultaneously** (for example, if one function has several potential implementations via an interface). Each panel is independent and has its own **"Pop Out"** button to open it in a dedicated full-screen tab.

> **Analogy:** Think of Peek buttons like footnotes in a book — they let you read the reference right there in context without flipping to a different page.

---

## 11. The Pop-Out Code Viewer

Sometimes, you want to examine a function's source code in a full-screen, dedicated browser tab without the graph in the way.

### Opening the Pop-Out Viewer

You can open the pop-out viewer in two ways:

1. **From the Code Viewer:** Click the **external link icon** (⧉) in the top-right corner of the Code Viewer panel.
2. **From Search Results:** Click the **arrow icon** that appears on hover in the right-hand side of any search result row.

### What the Pop-Out Shows

The pop-out tab renders the **fully interactive `CodeViewer` component** — identical to the one embedded in the main IDE, including all Peek buttons. You can continue drilling into callees recursively in this full-screen view.

The pop-out respects your current **light/dark theme**, ensuring colour consistency between the main window and the pop-out tab.

---

## 12. Settings & Configuration

Click the **gear/settings icon** on the Left Activity Bar to open the Settings sidebar. This panel controls global behaviour for the current session.

### 12.1 View Mode

A two-option toggle at the top:

| Option | Effect |
|---|---|
| **Logic View** | Displays all functions as individual nodes. Ideal for tracing call chains. |
| **Architecture View** | Groups functions inside their package boxes. Ideal for understanding project structure. |

### 12.2 Show External Packages

A checkbox labelled **"Show External Packages"**.

- **Checked:** The graph includes nodes from Go standard library packages and third-party dependencies (e.g., `fmt`, `net/http`).
- **Unchecked (default):** Only your own project's code is shown, keeping the graph clean and focused.

### 12.3 Switch Target Workspace

If you want to analyse a different Go project without restarting:

1. Type the **absolute filesystem path** to the new project in the text field (e.g., `/home/user/projects/another-service`).
2. Click **"Switch Target"**.
3. SlothKnight will re-analyse the new project and reload the canvas. This may take a few seconds.

Your active workspace path and Go module prefix are displayed in the "Active Workspace" card below the input field.

### 12.4 Package Exclusions

Below the workspace section is a collapsible **"Package Exclusions"** panel. This lists every package in your codebase.

- **Check a package** to hide it from the graph entirely.
- If you hide a parent package (e.g., `myapp/internal`), all its sub-packages are automatically hidden too (shown with a grey *"parent ignored"* label).
- Exclusions are saved in your browser's local storage so they persist across page reloads.

> **Tip:** Excluding noisy utility packages (like `myapp/internal/logger` or `myapp/pkg/testutil`) can dramatically clean up a cluttered graph.

---

## 13. Tips & Keyboard Shortcuts

| Shortcut / Tip | Description |
|---|---|
| `W A S D` | Pan the canvas camera. |
| `Shift + W A S D` | Pan at 3× speed ("sprint"). |
| **Scroll Wheel** | Zoom in and out on the canvas. |
| **Click empty canvas, then type** | Ensures the canvas has keyboard focus for WASD to work. |
| **Set an Anchor before searching** | You can set an anchor first, then search — the canvas will only show what is reachable from your anchor. |
| **Open multiple pop-out tabs** | Each pop-out is a separate browser tab. You can have several open at once for side-by-side comparison. |
| **Collapse noisy packages** | Click a package box header to collapse it. This is faster than using Package Exclusions for a temporary clean-up. |
| **Use Architecture View first** | When exploring a new codebase, start in Architecture View to get a sense of the overall package layout, then switch to Logic View to trace specific flows. |

---

## 14. Troubleshooting

### The graph is empty or says "No nodes found"

- Ensure the project path set in Settings is correct and points to a valid Go module (a directory containing a `go.mod` file).
- Try clicking the **Refresh** icon on the canvas toolbar to re-trigger analysis.

### Nodes are too small / I cannot read them

- Use the **Scroll Wheel** to zoom in.
- Use `Shift + W/A/S/D` for fast panning to navigate to a specific area.

### A function I know exists does not appear in Search

- Check the Settings sidebar → **Package Exclusions**. The package containing that function may be excluded.
- Also ensure **"Show External Packages"** is enabled if the function is from a dependency.

### The Code Viewer shows "Failed to load source"

- This typically means the backend cannot locate the source file on disk. Ensure the project path has not been moved or deleted since SlothKnight was started.
- Try switching the workspace to the same path again to force a re-analysis.

### Keyboard panning (WASD) is not working

- Click once on the blank canvas background to give it focus, then try again.

### The pop-out tab is blank or shows an error

- Ensure the main SlothKnight window (at `localhost:8080`) is still open and the backend server is running. The pop-out tab fetches data from the same backend.

---

*SlothKnight v1.0.0 · Built with Go and Next.js · © 2026 Dark Myth / Slothknight Contributors*
