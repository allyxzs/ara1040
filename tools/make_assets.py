#!/usr/bin/env python3
"""Generate print.png + demo.gif reflecting the dark cyan wind-farm UI (PIL only)."""
import math, os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(__file__), "..", "assets")
os.makedirs(ROOT, exist_ok=True)
W, H = 1200, 720
BG, CYAN, TXT, MUT, CARD = (4,20,29), (34,211,238), (232,251,255), (143,216,232), (10,42,56)

def font(sz, bold=False):
    for p in ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]:
        if os.path.exists(p):
            return ImageFont.truetype(p, sz)
    return ImageFont.load_default()

def turbine(d, cx, base, scale, angle, color=CYAN):
    hub_y = base - int(150*scale)
    d.line([(cx, base), (cx, hub_y)], fill=(190,240,255), width=max(3,int(6*scale)))
    L = 78*scale
    for k in range(3):
        a = angle + k*2*math.pi/3
        d.line([(cx, hub_y), (cx+L*math.cos(a), hub_y+L*math.sin(a))], fill=(230,250,255), width=max(3,int(7*scale)))
    d.ellipse([cx-8, hub_y-8, cx+8, hub_y+8], fill=color)

def frame(angle, wind=11.4, power="8.84"):
    im = Image.new("RGB", (W,H), BG); d = ImageDraw.Draw(im)
    for i in range(H):
        t = i/H
        d.line([(0,i),(W,i)], fill=(int(4+8*t), int(20+22*(1-t)), int(29+30*(1-t))))
    d.rounded_rectangle([36,30,90,84], 14, fill=(8,80,100))
    turbine(d, 63, 80, 0.28, angle)
    d.text((108,34), "ARA 1040", font=font(34,True), fill=TXT)
    d.text((108,74), "Wind Energy Monitor", font=font(20), fill=CYAN)
    for x in (950,1010,1070):
        d.rounded_rectangle([x,36,x+52,70], 17, outline=(60,140,160), fill=CYAN if x==950 else CARD)
        d.text((x+12,44), {950:"EN",1010:"PT",1070:"ES"}[x], font=font(16,True), fill=(4,34,46) if x==950 else TXT)
    cards = [("FLEET POWER", power+" MW"), ("CAPACITY FACTOR","42.1 %"), ("AVG WIND", f"{wind:.1f} m/s"), ("ALERTS","6")]
    for i,(k,v) in enumerate(cards):
        x = 36+i*282
        d.rounded_rectangle([x,116,x+262,228], 20, fill=CARD, outline=(30,90,110))
        d.text((x+20,134), k, font=font(14,True), fill=MUT)
        d.text((x+20,160), v, font=font(38,True), fill=TXT)
    # scene
    d.rounded_rectangle([36,252,760,640], 22, fill=(6,43,61), outline=(30,90,110))
    d.ellipse([-100,520,900,760], fill=(10,60,40))
    for i,(cx,base,sc) in enumerate([(150,600,1.0),(300,560,0.85),(450,605,1.05),(600,555,0.8),(700,600,0.95)]):
        turbine(d, cx, base, sc, angle*(1+i*0.13), (250,204,21) if i==0 else CYAN)
        d.rounded_rectangle([cx-44,base+8,cx+44,base+32], 10, fill=(0,0,0))
        d.text((cx-36,base+12), f"T0{i+1}", font=font(14,True), fill=TXT)
    # control card
    d.rounded_rectangle([784,252,1164,640], 22, fill=CARD, outline=(30,90,110))
    d.text((810,276), "SELECTED TURBINE", font=font(14,True), fill=MUT)
    d.text((810,302), "T01 · Serra Alta 01", font=font(24,True), fill=TXT)
    d.text((810,356), f"Wind  {wind:.1f} m/s", font=font(20), fill=TXT)
    d.rounded_rectangle([810,398,1138,410], 6, fill=(40,80,95))
    fx = 810 + int((wind/30)*328)
    d.rounded_rectangle([810,398,fx,410], 6, fill=CYAN)
    d.ellipse([fx-11,393,fx+11,415], fill=TXT)
    d.text((810,428), "cut-in 3      rated 12      cut-out 25", font=font(14), fill=MUT)
    for i,(lab,on) in enumerate([("Online",True),("Offline",False),("Maintenance",False)]):
        x=810+i*118
        d.rounded_rectangle([x,478,x+108,518], 20, fill=CYAN if on else (16,55,70), outline=(60,140,160))
        d.text((x+12,489), lab, font=font(14,True), fill=(4,34,46) if on else TXT)
    d.text((810,548), "2 565 kW · 86% of rated", font=font(19,True), fill=CYAN)
    d.text((810,584), "Drag past 25 m/s: cut-out shutdown", font=font(15), fill=MUT)
    return im

frame(0.4).save(os.path.join(ROOT,"print.png"))
frames = []
for i in range(24):
    wind = 8 + 6*math.sin(i/24*2*math.pi)
    frames.append(frame(i*0.45, wind=max(2.0,wind), power=f"{6.5+2.2*math.sin(i/24*2*math.pi):.2f}"))
frames[0].save(os.path.join(ROOT,"demo.gif"), save_all=True, append_images=frames[1:], duration=110, loop=0)
print("assets written to", ROOT)
