<p align="center">
  <img src="assets/readme/hero.svg" alt="Project Title: one line that says what the project does" width="100%">
</p>

<p align="center">
  <a href="<repo-link>"><img src="https://img.shields.io/github/license/<repo-link>?style=flat-square" alt="License"/></a>
  <a href="<repo-link>/stargazers"><img src="https://img.shields.io/github/stars/<repo-link>?style=flat-square" alt="Stars"/></a>
  <a href="<repo-link>/network/members"><img src="https://img.shields.io/github/forks/<repo-link>?style=flat-square" alt="Forks"/></a>
  <a href="https://visitor-badge.laobi.icu/badge?page_id=<repo-link>"><img src="https://visitor-badge.laobi.icu/badge?page_id=<repo-link>" alt="Visitors"/></a>
</p>



Add a concise description of your project.

## Table of Contents

- [Table of Contents](#table-of-contents)
- [📓 Markdown Features Examples](#-markdown-features-examples)
  - [🗂️ Text Boxes](#️-text-boxes)
  - [🔽 Expandable text](#-expandable-text)
  - [📋 List](#-list)
  - [🃏 Animated cards](#-animated-cards)
  - [🖱️ Hover text](#️-hover-text)
  - [📊 Table](#-table)
  - [📈 Flow Chart](#-flow-chart)
  - [🗺️ Map Example](#️-map-example)
- [⚙️ Installation Instructions](#️-installation-instructions)
  - [📌 Prerequisites](#-prerequisites)
  - [🪜 Steps](#-steps)
- [🚀 Usage](#-usage)
  - [🏃 Run Instructions](#-run-instructions)
  - [▶️ Example Command](#️-example-command)
  - [📤 Expected Output](#-expected-output)
- [🤝 Contributing](#-contributing)
- [📜 License](#-license)
- [🤝 Collaborators](#-collaborators)


## 📓 Markdown Features Examples

### 🗂️ Text Boxes

> This is a simple text box.

> [!NOTE]
> Useful information that users should know, even when skimming content.

> [!TIP]
> Helpful advice for doing things better or more easily.

> [!IMPORTANT]
> Key information users need to know to achieve their goal.

> [!WARNING]
> Urgent info that needs immediate user attention to avoid problems.

> [!CAUTION]
> Advises about risks or negative outcomes of certain actions.


### 🔽 Expandable text

<details>
<summary>Click to expand</summary>

This is the hidden content that shows when you expand the dropdown.

- Item 1
- Item 2
- Item 3

</details>

### 📋 List

- ✅ Feature 1
- ✅ Feature 2
- ✅ Feature 3

### 🃏 Animated cards

Use them to show how the project works, not to repeat the table of contents.

<p align="center">
  <img src="assets/readme/flow.svg" alt="How it works: the input goes into the process and becomes the output" width="100%">
</p>

### 🖱️ Hover text

This is a [hover text](## "your hover text") example.

### 📊 Table


| Feature          | Project A            | Project B            | Project C            |
|------------------|----------------------|----------------------|----------------------|
| Ease of Use      | ⭐⭐⭐⭐⭐               | ⭐⭐⭐⭐                | ⭐⭐⭐                 |
| Performance      | ⭐⭐⭐⭐                | ⭐⭐⭐⭐⭐               | ⭐⭐⭐⭐⭐               |
| Community Support| ⭐⭐⭐⭐⭐               | ⭐⭐⭐                 | ⭐⭐⭐⭐                |
| Documentation    | ⭐⭐⭐⭐⭐               | ⭐⭐⭐⭐                | ⭐⭐                  |



### 📈 Flow Chart

```mermaid
graph TD;
    A-->B;
    A-->C;
    B-->D;
    C-->D;
```

### 🗺️ Map Example

```geojson
{
  "type": "FeatureCollection",
  "features": [
    {
      "type": "Feature",
      "id": 1,
      "properties": {
        "ID": 0
      },
      "geometry": {
        "type": "Polygon",
        "coordinates": [
          [
            [
              -90,
              35
            ],
            [
              -90,
              30
            ],
            [
              -85,
              30
            ],
            [
              -85,
              35
            ],
            [
              -90,
              35
            ]
          ]
        ]
      }
    }
  ]
}
```

## ⚙️ Installation Instructions

To set up the development environment, follow these steps:

### 📌 Prerequisites

- Python 3.8 or later
- Git

### 🪜 Steps

<p align="center">
  <img src="assets/readme/install.svg" alt="Clone the repository, create a virtual environment, install the requirements, run the application" width="100%">
</p>

1. **Clone the repository:**

   ```bash
   git clone https://github.com/yourusername/your-repo.git
   cd your-repo
   ```

2. **Create a virtual environment:**

   ```bash
   python3 -m venv .venv
   source .venv/bin/activate  # On Windows use `.venv\Scripts\activate`
   ```

3. **Install the requirements:**

   ```bash
   pip install -r requirements.txt
   ```

4. **Run the application:**

   ```bash
   python main.py
   ```

## 🚀 Usage

### 🏃 Run Instructions

<p align="center">
  <img src="assets/readme/run.svg" alt="Activate the environment, prepare the data, train the model, evaluate the result" width="100%">
</p>

1. **Activate the environment:**

   ```bash
   source .venv/bin/activate
   ```

2. **Prepare the data:**

   ```bash
   python prepare.py
   ```

3. **Train the model:**

   ```bash
   python train.py
   ```

4. **Evaluate the result:**

   ```bash
   python evaluate.py
   ```

### ▶️ Example Command

```bash
python main.py --help
```

### 📤 Expected Output

```text
Usage: main.py [OPTIONS]
Options:
  --help  Show this message and exit.
```


## 🤝 Contributing

<p align="center">
  <img src="assets/readme/contributing.svg" alt="Fork, branch, commit, push, open a pull request, merged" width="100%">
</p>

> [!IMPORTANT]
> First read the [CONTRIBUTING.md](CONTRIBUTING.md) file.

Contributions are what make the open-source community amazing. To contribute:

1. Fork the project.
2. Create a feature branch (`git checkout -b feature/new-feature`).
3. Commit your changes (`git commit -m 'Add some feature'`).
4. Push to the branch (`git push origin feature/new-feature`).
5. Open a Pull Request.



## 📜 License

<p align="center">
  <img src="assets/readme/license.svg" alt="General Public License: use, modify and share. Shared changes keep the same license." width="100%">
</p>

This project is licensed under the **[General Public License](LICENSE)**.


## 🤝 Collaborators

> [!IMPORTANT]
> Use https://api.github.com/users/your_github_user_name to get your GitHub user information.

We thank the following people who contributed to this project:

<p align="center">
  <a href="https://github.com/MatheusFS-dev" title="Matheus Ferreira"><img src="assets/readme/people/MatheusFS-dev.svg" alt="Matheus Ferreira on GitHub" width="32%"></a>
  <a href="https://github.com/<github-user>" title="Contributor Name"><img src="assets/readme/people/contributor-a.svg" alt="Contributor Name on GitHub" width="32%"></a>
  <a href="https://github.com/<github-user>" title="Contributor Name"><img src="assets/readme/people/contributor-b.svg" alt="Contributor Name on GitHub" width="32%"></a>
</p>
