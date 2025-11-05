# Fileter

Fileter is a simple Go-based application that automatically categorizes files into folders based on **file extensions**.  
It is **dynamic**, **interactive**, and saves **persistent category configurations** on Linux systems.

---

## Features

- Categorize files by extension (e.g., `.pdf`, `.jpg`, `.mp4`).
- Save categories permanently in `~/.config/fileter/config.json`.
- Add custom categories dynamically.
---

## Requirements

- **Linux / Unix-like OS** (e.g., macOS, WSL)
- **Go 1.18+**

---

## Installation

1. Verify Go installation:
   ```bash
   go version
   ```

2. Download the `fileter.go` file and save it in any directory.

3. Run it using:
   ```bash
   go run fileter.go
   ```

---

## Usage

1. Launch the program:
   ```
   Fileter - Smart File Sorter
   -----------------------------
   Enter source directory:
   Enter target directory:
   ```

   Example:
   ```
   Enter source directory: ~/Downloads
   Enter target directory: ~/Sorted
   ```

2. Choose categories:
   ```
   Include Documents category? (y/n): y
   Include Media category? (y/n): y
   ```

3. Add a custom category:
   ```
   Do you want to add a custom category? (y/n): y
   Enter custom category name: Archives
   Enter file extensions for this category (comma-separated, e.g. .zip,.rar,.7z): .zip,.rar
   ```

4. Start sorting:
   ```
   Type OK to start sorting, or anything else to cancel:
   OK
   ```

5. The result:
   ```
   Moved report.pdf -> Documents
   Moved movie.mp4 -> Media
   Moved backup.zip -> Archives
   Done. Files have been categorized successfully.
   ```

---

## Configuration File

Stored at:
```
~/.config/fileter/config.json
```

Example:
```json
[
  {
    "name": "Documents",
    "extensions": [".pdf", ".doc", ".docx", ".xls", ".xlsx", ".txt", ".csv", ".ppt", ".pptx"]
  },
  {
    "name": "Media",
    "extensions": [".jpg", ".jpeg", ".png", ".gif", ".mp4", ".mkv", ".avi", ".mp3", ".wav"]
  },
  {
    "name": "Archives",
    "extensions": [".zip", ".rar", ".7z"]
  }
]
```

You can manually edit this file using any text editor (`nano`, `vim`, `code`, etc).

---

## Example Output

Before:
```
~/Downloads/
├── movie.mp4
├── report.pdf
├── backup.zip
```

After:
```
~/Sorted/
├── Documents/
│   └── report.pdf
├── Media/
│   └── movie.mp4
└── Archives/
    └── backup.zip
```

---

## Key Functions

| Function | Description |
|-----------|-------------|
| `expandPath()` | Expands `~` into the user’s home directory |
| `loadCategories()` | Loads category configurations |
| `saveCategories()` | Saves new categories to `config.json` |

---

## Notes

- Files that do not match any category are **not moved**.
- If the configuration file is corrupted, default categories will be restored.
- Use absolute paths if directory errors occur.