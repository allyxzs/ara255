#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (960x540) com PIL.

Cena: vinho/rosé, caixa de presente herói à esquerda (a tampa abre no
GIF revelando a ideia vencedora) e divisão de custos à direita, com os
números reais da demo (arrecadado R$ 550, cota R$ 120).
"""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
L, A = 960, 540
BG, VIDRO, BORDA = (42, 10, 20), (76, 5, 25), (150, 60, 80)
TEXTO, MUTED, ROSE = (255, 241, 242), (253, 164, 175), (251, 113, 133)


def fonte(tamanho, negrito=False):
    nome = "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"
    for pasta in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        if os.path.exists(pasta + nome):
            return ImageFont.truetype(pasta + nome, tamanho)
    return ImageFont.load_default()


def cena(fracao):
    img = Image.new("RGB", (L, A), BG)
    dr = ImageDraw.Draw(img)
    dr.ellipse([660, -240, 1160, 260], fill=(136, 19, 55))
    dr.text((36, 28), "ARA 255 · Presentes em Grupo", font=fonte(30, True), fill=TEXTO)
    dr.text((36, 68), "Aniversário de 80 anos da Vó Cida · surpresa",
            font=fonte(16), fill=MUTED)
    # cartão da caixa herói
    dr.rounded_rectangle([36, 104, 396, 504], 22, fill=VIDRO, outline=BORDA)
    # brilho da revelação
    if fracao > 0.45:
        dr.ellipse([116, 130, 316, 300], fill=(120, 40, 60))
    # corpo + fita
    dr.rounded_rectangle([116, 262, 316, 402], 12, fill=(190, 18, 60))
    dr.rectangle([205, 262, 227, 402], fill=(253, 164, 175))
    for x, y in ((150, 300), (272, 340), (160, 366)):
        dr.ellipse([x, y, x + 12, y + 12], fill=(254, 205, 211))
    # tampa que sobe/gira com a animação
    dx, dy = int(-70 * fracao), int(-64 * fracao)
    dr.rounded_rectangle([104 + dx, 224 + dy, 328 + dx, 268 + dy], 12, fill=(225, 29, 72))
    dr.rectangle([205 + dx, 224 + dy, 227 + dx, 268 + dy], fill=(253, 164, 175))
    # laço
    dr.ellipse([158 + dx, 188 + dy, 212 + dx, 230 + dy], outline=ROSE, width=10)
    dr.ellipse([220 + dx, 188 + dy, 274 + dx, 230 + dy], outline=(253, 164, 175), width=10)
    if fracao > 0.75:
        dr.text((216, 428), "Kit jardinagem premium", font=fonte(21, True),
                fill=TEXTO, anchor="ma")
        dr.text((216, 458), "R$ 549,90 · cabe, sobram R$ 0,10", font=fonte(15),
                fill=MUTED, anchor="ma")
    else:
        dr.text((216, 436), "clique para revelar…", font=fonte(16), fill=MUTED, anchor="ma")
    # divisão de custos
    dr.rounded_rectangle([412, 104, 924, 504], 22, fill=VIDRO, outline=BORDA)
    dr.text((436, 120), "Divisão de custos · cota R$ 120,00", font=fonte(19, True), fill=TEXTO)
    pessoas = [("Lia", 150, "confirmado"), ("Mia", 150, "confirmado"),
               ("Rafa", 150, "confirmado"), ("Theo", 100, "faltam R$ 20 p/ cota"),
               ("Bento", 0, "não confirmou")]
    for i, (nome, valor, nota) in enumerate(pessoas):
        y = 162 + i * 58
        dr.text((436, y), nome, font=fonte(16, True), fill=TEXTO)
        dr.text((520, y + 2), nota, font=fonte(13), fill=MUTED)
        dr.text((900, y), f"R$ {valor},00", font=fonte(16, True), fill=TEXTO, anchor="ra")
        dr.rounded_rectangle([436, y + 26, 900, y + 40], 7, fill=(76, 5, 25))
        cheia = int(464 * valor / 150)
        if cheia > 14:
            dr.rounded_rectangle([436, y + 26, 436 + cheia, y + 40], 7, fill=ROSE)
    dr.text((436, 462), "Arrecadado R$ 550,00 de R$ 600,00", font=fonte(17, True), fill=ROSE)
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(1.0).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(f / 11) for f in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets/print.png e assets/demo.gif gerados")


if __name__ == "__main__":
    main()
