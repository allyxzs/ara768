#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): a gaiola do canário na
galeria da mina; no GIF o pássaro tosse (decisão pausar da demo) e a placa
de erro acende. Valores lidos da saída real da demo."""
import math
import os
import re
import subprocess

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
W, H = 820, 460


def fonte(tam, negrito=False):
    nome = "DejaVuSerif-Bold.ttf" if negrito else "DejaVuSerif.ttf"
    caminho = f"/usr/share/fonts/truetype/dejavu/{nome}"
    return ImageFont.truetype(caminho, tam) if os.path.exists(caminho) else ImageFont.load_default()


def valores_demo():
    saida = subprocess.run([os.path.join(RAIZ, "bin", "ara768"), "demo"],
                           capture_output=True, text=True, check=True).stdout
    m = re.search(r"Erro: canário ([\d,]+)% × estável ([\d,]+)%", saida)
    decisao = re.search(r"decisão (\w+)", saida).group(1)
    return decisao, m.group(1), m.group(2)


def canario(d, cx, cy, tosse=0.0):
    """O pássaro no poleiro; tosse>0 inclina e abre o bico."""
    incl = int(10 * tosse)
    # rabo
    d.polygon([(cx - 34, cy + 16), (cx - 78, cy + 44), (cx - 64, cy + 56), (cx - 26, cy + 30)],
              fill=(224, 168, 31), outline=(169, 124, 6))
    # corpo
    d.ellipse([cx - 46, cy - 26, cx + 44, cy + 42], fill=(242, 196, 28), outline=(169, 124, 6), width=3)
    # asa (bate quando tosse)
    asa_y = cy - int(14 * tosse)
    d.ellipse([cx - 30, asa_y - 6, cx + 26, asa_y + 30], fill=(224, 168, 31), outline=(169, 124, 6), width=3)
    # cabeça
    hx, hy = cx + 40 + incl, cy - 34 + int(8 * tosse)
    d.ellipse([hx - 26, hy - 26, hx + 26, hy + 26], fill=(242, 196, 28), outline=(169, 124, 6), width=3)
    d.ellipse([hx + 4, hy - 12, hx + 14, hy - 2], fill=(36, 26, 18))
    abertura = int(10 * tosse)
    d.polygon([(hx + 24, hy - 4), (hx + 52, hy + 2 - abertura), (hx + 24, hy + 8)],
              fill=(224, 123, 31), outline=(150, 80, 10))
    if tosse > 0.4:
        d.polygon([(hx + 24, hy + 10), (hx + 48, hy + 16 + abertura), (hx + 22, hy + 16)],
                  fill=(224, 123, 31), outline=(150, 80, 10))
    # pés no poleiro
    d.line([(cx - 8, cy + 40), (cx - 8, cy + 58)], fill=(179, 118, 26), width=4)
    d.line([(cx + 14, cy + 40), (cx + 14, cy + 58)], fill=(179, 118, 26), width=4)


def cena(quadro, total, decisao, erro_can, erro_est):
    img = Image.new("RGB", (W, H), (23, 16, 10))
    d = ImageDraw.Draw(img)
    # halo do lampião / centro da galeria
    for raio in range(330, 60, -18):
        t = 1 - raio / 330
        cor = (int(23 + 51 * t), int(16 + 40 * t), int(10 + 28 * t))
        d.ellipse([410 - raio, 225 - raio * 0.72, 410 + raio, 225 + raio * 0.72], fill=cor)
    # arcos de tora
    for margem, largura, cor in ((26, 26, (90, 70, 50)), (86, 18, (74, 56, 38))):
        d.arc([margem, 18, W - margem, 560], 180, 360, fill=cor, width=largura)
    for x in (52, W - 86):
        d.rectangle([x, 120, x + 34, 404], fill=(107, 82, 54), outline=(58, 42, 26), width=3)
        for y in range(140, 404, 48):
            d.line([(x, y), (x + 34, y)], fill=(90, 70, 50), width=3)
    d.rectangle([52, 66, W - 52, 96], fill=(107, 82, 54), outline=(58, 42, 26), width=3)
    # chão, dormentes, trilhos
    d.rectangle([0, 398, W, H], fill=(46, 33, 21))
    for x in range(10, W, 64):
        d.rectangle([x, 414, x + 34, 442], fill=(74, 56, 38))
    d.line([(0, 420), (W, 420)], fill=(138, 138, 138), width=5)
    d.line([(0, 436), (W, 436)], fill=(110, 110, 110), width=5)
    # lampião
    lx, ly = 150, 168
    d.ellipse([lx - 74, ly - 74, lx + 74, ly + 74], fill=(74, 56, 30))
    d.line([(lx, 96), (lx, ly - 44)], fill=(138, 138, 138), width=4)
    d.rounded_rectangle([lx - 26, ly - 40, lx + 26, ly + 34], 10, fill=(242, 182, 60),
                        outline=(43, 43, 43), width=4)
    d.ellipse([lx - 13, ly - 16, lx + 13, ly + 18], fill=(255, 233, 168))
    d.rectangle([lx - 32, ly + 34, lx + 32, ly + 48], fill=(43, 43, 43))
    # placa da regra
    d.rounded_rectangle([596, 116, 788, 196], 4, fill=(122, 98, 56), outline=(58, 42, 26), width=4)
    d.text((692, 134), "REGRA DA MINA", font=fonte(15, True), fill=(253, 243, 216), anchor="mm")
    d.text((692, 158), "se o canário tossir,", font=fonte(14), fill=(253, 243, 216), anchor="mm")
    d.text((692, 178), "ninguém desce mais", font=fonte(14), fill=(253, 243, 216), anchor="mm")
    # vagonete
    vx, vy = 648, 330
    for dx, dy, r in ((28, 6, 20), (72, -8, 26), (118, 4, 19)):
        d.ellipse([vx + dx - r, vy + dy - r, vx + dx + r, vy + dy + r], fill=(43, 43, 43))
    d.polygon([(vx, vy + 12), (vx + 152, vy + 12), (vx + 134, vy + 76), (vx + 18, vy + 76)],
              fill=(90, 70, 50), outline=(46, 33, 21))
    for y in (vy + 34, vy + 56):
        d.line([(vx + 6, y), (vx + 146, y)], fill=(74, 56, 38), width=4)
    for dx in (34, 118):
        d.ellipse([vx + dx - 17, vy + 70, vx + dx + 17, vy + 104], fill=(43, 43, 43),
                  outline=(110, 110, 110), width=5)
    # corrente + gaiola (balanço leve)
    progresso = quadro / max(1, total - 1)
    balanco = int(7 * math.sin(progresso * math.pi * 3))
    gx, gy = 410 + balanco, 118          # topo da gaiola
    d.line([(410, 96), (gx, gy)], fill=(154, 154, 154), width=5)
    # tosse em pulsos depois do meio do GIF
    tosse = 0.0
    if progresso > 0.4:
        tosse = abs(math.sin((progresso - 0.4) * math.pi * 6))
    # cúpula e barras
    d.pieslice([gx - 118, gy - 6, gx + 118, gy + 130], 180, 360, outline=(201, 162, 39), width=5)
    for i in range(-5, 6):
        x = gx + i * 22
        topo = gy + 62 - int(58 * math.sqrt(max(0.0, 1 - (i / 5.6) ** 2)))
        d.line([(x, topo), (x, gy + 238)], fill=(201, 162, 39), width=4)
    d.rectangle([gx - 118, gy + 62, gx + 118, gy + 238], outline=(201, 162, 39), width=5)
    # poleiro + canário (atrás das barras da frente seria ideal; desenhado e
    # as barras redesenhadas por cima para dar profundidade)
    d.rounded_rectangle([gx - 96, gy + 196, gx + 96, gy + 206], 5, fill=(107, 82, 54),
                        outline=(58, 42, 26))
    canario(d, gx - 6, gy + 138, tosse)
    for i in range(-5, 6, 2):
        x = gx + i * 22
        d.line([(x, gy + 62), (x, gy + 238)], fill=(201, 162, 39), width=4)
    d.rectangle([gx - 124, gy + 238, gx + 124, gy + 264], fill=(138, 109, 26), outline=(94, 74, 16), width=3)
    d.text((gx, gy + 251), "BUSCA 5.2.0 · 10%", font=fonte(13, True), fill=(253, 243, 216), anchor="mm")
    # balão de fala
    if tosse > 0.35:
        d.rounded_rectangle([gx + 96, gy + 52, gx + 216, gy + 92], 14, fill=(253, 250, 242),
                            outline=(36, 26, 18), width=3)
        d.text((gx + 156, gy + 72), "cof… cof…", font=fonte(17, True), fill=(36, 26, 18), anchor="mm")
    # título e veredito
    d.text((410, 20), "ARA 768 · Deploy Canário", font=fonte(25, True), fill=(242, 227, 194), anchor="ma")
    if progresso > 0.55:
        d.rounded_rectangle([196, 400, 624, 436], 6, fill=(253, 246, 224), outline=(179, 90, 8), width=3)
        d.text((410, 418), f"{decisao} — erro canário {erro_can}% × estável {erro_est}%",
               font=fonte(16, True), fill=(179, 90, 8), anchor="mm")
    return img


def main():
    decisao, erro_can, erro_est = valores_demo()
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    total = 14
    cena(total - 1, total, decisao, erro_can, erro_est).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(q, total, decisao, erro_can, erro_est) for q in range(total)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=240, loop=0)
    print("print.png e demo.gif gerados")


if __name__ == "__main__":
    main()
