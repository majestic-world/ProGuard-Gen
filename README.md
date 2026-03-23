# Pro Guard Keygen

> Gerador de dicionário para ofuscação [ProGuard](https://www.guardsquare.com/proguard) — palavras únicas, comprimento variável e estilo camelCase aleatório.

<p align="center">
  <img src="https://img.shields.io/badge/.NET-10.0-512BD4?style=for-the-badge&logo=dotnet&logoColor=white" />
  <img src="https://img.shields.io/badge/Native_AOT-Enabled-512BD4?style=for-the-badge&logo=dotnet&logoColor=white" />
  <img src="https://img.shields.io/badge/Platform-Windows-0078D4?style=for-the-badge&logo=windows&logoColor=white" />
  <img src="https://img.shields.io/badge/Output-Console-222222?style=for-the-badge&logo=gnometerminal&logoColor=white" />
</p>

---

## Funcionalidades

- Dicionário interno com todas as letras `a–z`
- Define quantas combinações gerar
- Define comprimento mínimo e máximo — cada palavra recebe um tamanho aleatório dentro do range
- Estilo camelCase: primeira letra sempre minúscula, demais com 50% de chance de ser maiúscula
- Garante que nenhuma palavra se repita (`HashSet`)
- Salva `output.txt` na mesma pasta do executável com header identificador

---

## Exemplo de output

```
# ╔══════════════════════════════════╗
# ║   Pro Guard Keygen  ·  By Mk    ║
# ╚══════════════════════════════════╝
# Words: 100  |  Length: 5-8

rfbKou nucPmd jWoowL zkXbfb zArzll
wTafwd nQecio xVzaoy hAznjk wXzbrd
kPntca zVxsei bJypru dTwteq xTutxm
```

---

## Build

Requer [.NET 10 SDK](https://dotnet.microsoft.com/download).

### Release normal

```bash
dotnet publish -c Release -r win-x64
```

### Native AOT (binário único, sem runtime)

```bash
dotnet publish -c Release -r win-x64 -p:PublishAot=true
```

> O executável gerado estará em `bin\Release\net10.0\win-x64\publish\`

---

## Uso

Execute o binário e responda as perguntas:

```
=== Pro Guard Dictionary Generator ===

How many combinations to generate? 100
Minimum word length? 5
Maximum word length? 8

Generating 100 unique words (length 5-8)...
Done! 100 words saved to: C:\...\output.txt
```
