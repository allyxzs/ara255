# ARA 255 · Presentes em Grupo

![Demonstração do ARA 255](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 255">

**Organizar surpresas e dividir custos — sem climão e sem vazar o segredo.**

O ARA 255 planeja o presente coletivo: o grupo vota nas ideias, cada
pessoa vê quanto já colocou em relação à cota igualitária, e o agente
diz se a ideia vencedora cabe no arrecadado (e quanto sobra). Ele também
avisa quem ainda não confirmou e — o clássico — se o homenageado entrou
sem querer no grupo da surpresa. Tudo roda **na sua máquina**, em Go só
com a biblioteca padrão: nenhuma rede externa, a surpresa não sai daqui.

## Demonstração (saída real, conferida)

`./bin/ara255 demo` roda offline com dados fictícios fixos
(referência 2026-12-16): os 80 anos da Vó Cida.

```json
{
  "ocasiao": "Aniversário de 80 anos",
  "homenageado": "Vó Cida",
  "orcamento": "R$ 600,00",
  "arrecadado": "R$ 550,00",
  "falta_orcamento_centavos": 5000,
  "cota": "R$ 120,00",
  "confirmados": 4,
  "vencedora": {"titulo": "Kit jardinagem premium", "preco_centavos": 54990, "votos": 4},
  "vencedora_cabe_no_arrecadado": true,
  "sobra_apos_ideia_centavos": 10,
  "alertas": ["Bento ainda não confirmou participação"]
}
```

Cinco participantes, cota de R$ 120,00: Lia, Mia e Rafa colocaram
R$ 150,00 cada (R$ 30,00 acima da cota), Theo R$ 100,00 (faltam
R$ 20,00) e Bento ainda não confirmou. A ideia vencedora cabe no
arrecadado — sobram exatos R$ 0,10.

![Interface do ARA 255: caixa de presente vinho/rosé e divisão de custos](assets/print.png)

![Gráfico da divisão de custos](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (zero dependências).

```bash
./bin/ara255 demo                          # demonstração offline (JSON)
./bin/ara255 planejar exemplo/presente.json # a sua surpresa
./bin/ara255 grafico assets/grafico.svg    # gráfico SVG determinístico
./bin/ara255 serve                         # interface em http://127.0.0.1:2550
make check                                 # testes + gráfico byte a byte
```

Na interface web (vinho/rosé), clique na caixa de presente para abrir a
tampa e revelar a ideia vencedora; vote nas ideias com o coração e veja
o ranking mudar; as barras mostram a divisão de custos por pessoa.

## Formato de entrada

```json
{
  "ocasiao": "Aniversário de 80 anos",
  "homenageado": "Vó Cida",
  "data": "2026-12-20",
  "orcamento_centavos": 60000,
  "manter_segredo": true,
  "participantes": [
    {"nome": "Lia", "contribuicao_centavos": 15000, "confirmado": true}
  ],
  "ideias": [
    {"titulo": "Kit jardinagem premium", "preco_centavos": 54990, "votos": 4}
  ]
}
```

Valores em centavos inteiros; só contribuições confirmadas entram no
arrecadado; empate de votos desempata pelo menor preço.

## API local

| Rota | O que devolve |
|---|---|
| `GET /` | interface web |
| `GET /api/health` | `{"ok":true,"agente":"ara255","porta":2550}` |
| `GET /api/demo` | plano da demonstração |
| `POST /api/analisar` | plano da sua surpresa (JSON no corpo) |

## Testes

```bash
go test ./... -count=1
```

16 testes cobrem demo determinística, cota/divisão, desempate, alertas
(não confirmado, homenageado no grupo), mascaramento de segredos,
validação, gráfico e o servidor (health, demo, POST, página, erro 400).

## Privacidade

Servidor só em `127.0.0.1:2550`, sem CDN, sem telemetria, sem rede
externa. Nomes da demonstração são fictícios; segredos que aparecerem
nos textos são mascarados (`••••`).

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
