<p align="center">
  <img src="./assets/icon.ico" width="96" height="96" alt="">
</p>

<h1 align="center">ProGuard Gen</h1>

<p align="center">
  <strong>Gerador de dicionários de ofuscação para o ProGuard.</strong><br>
  Escolha quantas palavras únicas gerar e defina o intervalo de comprimentos.
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Plataformas-Windows%2C%20Linux%20e%20macOS-356FA3" alt="Plataformas: Windows, Linux e macOS">
  <img src="https://img.shields.io/badge/Linguagem-Go-537383" alt="Linguagem: Go">
  <img src="https://img.shields.io/badge/Interface-CLI-596574" alt="Interface: linha de comando">
</p>

<p align="center">
  <a href="#build-e-uso"><strong>Compilar e executar</strong></a> ·
  <a href="#proguard">Configurar o ProGuard</a>
</p>

<br>

<p align="center">
  <img src="./assets/image.png" width="90%" alt="Terminal no Windows mostrando a geração de 1.024 palavras de 4 a 8 letras e o caminho do arquivo de saída.">
</p>

## Integrações

### ProGuard

Para usar as palavras como nomes de campos e métodos, coloque o **output.txt** ao lado do arquivo de configuração do ProGuard e adicione esta opção:

```text
-obfuscationdictionary output.txt
```

O [manual do ProGuard](https://www.guardsquare.com/manual/configuration/usage#obfuscationdictionary) lista as opções equivalentes para classes e pacotes.

## Build e uso

Para compilar, instale [Go 1.22 ou superior](https://go.dev/dl/) e GNU Make. O executável não precisa do Go para rodar.

```sh
make build
```

O comando gera **ProGuard Gen.exe** no Windows e **proguard-gen** no Linux e macOS. No Windows, o primeiro build pode baixar o gerador que incorpora o ícone ao executável.

Para compilar e executar em um passo:

```sh
make run
```

Informe a quantidade de palavras e os comprimentos mínimo e máximo. O gerador rejeita pedidos impossíveis, como 27 palavras de uma só letra. Cada palavra começa com uma letra ASCII minúscula; ao gerar as demais letras, o programa sorteia maiúsculas com 40% de chance.

O gerador salva **output.txt** ao lado do executável, com até dez palavras por linha. **Uma nova geração substitui o arquivo anterior.**

## Licença

[Apache License 2.0](./LICENSE).

Crédito: **Mk**.
