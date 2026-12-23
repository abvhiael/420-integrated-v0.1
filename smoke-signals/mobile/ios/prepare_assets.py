from pathlib import Path
from PIL import Image, ImageOps
root=Path(__file__).resolve().parent/"SmokeSignals"/"Assets.xcassets"
logo=Image.open(root/"Brand.imageset"/"logo.png").convert("RGBA")
canvas=Image.new("RGB",(1024,1024),"#191a16")
logo.thumbnail((860,860),Image.Resampling.LANCZOS)
canvas.paste(logo,((1024-logo.width)//2,(1024-logo.height)//2),logo)
canvas.save(root/"AppIcon.appiconset"/"AppIcon.png",format="PNG")
