import wave,struct,math,hashlib,sys
p=sys.argv[1]
with wave.open(p,"wb") as f:
    f.setnchannels(1);f.setsampwidth(2);f.setframerate(8000)
    f.writeframes(b"".join(struct.pack("<h",int(500*math.sin(2*math.pi*220*i/8000))) for i in range(240000)))
print("0x"+hashlib.sha256(open(p,"rb").read()).hexdigest())
