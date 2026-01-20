import random
import cv2
import numpy as np
import os
from PIL import Image, ImageDraw, ImageFont

# Config
OUTPUT_DIR = "dataset"
IMAGES_DIR = os.path.join(OUTPUT_DIR, "images")
LABELS_DIR = os.path.join(OUTPUT_DIR, "labels")
os.makedirs(IMAGES_DIR, exist_ok=True)
os.makedirs(LABELS_DIR, exist_ok=True)

NUM_SAMPLES = 10 
# Note: User should find a real blank KTP template. We will create a dummy white card for demo.
WIDTH, HEIGHT = 856, 540 # Standard ID card ratio approx

def generate_synthetic_ktp(id):
    # 1. Create Blank Card (White Background)
    img = Image.new('RGB', (WIDTH, HEIGHT), color=(230, 240, 255))
    draw = ImageDraw.Draw(img)
    
    # 2. Add Fixed Text (Header)
    try:
        font = ImageFont.truetype("arial.ttf", 20)
    except:
        font = ImageFont.load_default()
        
    draw.text((300, 30), "PROVINSI DKI JAKARTA", fill="black", font=font)
    draw.text((320, 55), "JAKARTA SELATAN", fill="black", font=font)
    
    # 3. Generate NIK
    nik_x, nik_y = 180, 100
    nik_text = "".join([str(random.randint(0, 9)) for _ in range(16)])
    
    # Draw NIK
    draw.text((nik_x, nik_y), "NIK", fill="black", font=font)
    
    # Simulate NIK Area (The digits)
    nik_digits_x = 250
    draw.text((nik_digits_x, nik_y), nik_text, fill="black", font=font)
    
    # Calculate BBox for NIK (Approximate based on text size)
    # Using simple fixed offsets for this demo
    nik_w, nik_h = 240, 30
    nik_bbox = [nik_digits_x, nik_y, nik_w, nik_h]
    
    # 4. Generate Signature
    sig_x, sig_y = 600, 400
    sig_w, sig_h = 100, 50
    
    # Draw a random scribbly line to simulate signature
    points = []
    for _ in range(5):
        points.append((random.randint(sig_x, sig_x+sig_w), random.randint(sig_y, sig_y+sig_h)))
    draw.line(points, fill="blue", width=2)
    
    sig_bbox = [sig_x, sig_y, sig_w, sig_h]
    
    # 5. Save Image
    filename = f"ktp_synth_{id}"
    img.save(os.path.join(IMAGES_DIR, f"{filename}.jpg"))
    
    # 6. Save Label (YOLO Format: class x_center y_center w h - normalized)
    # class 0: nik, class 1: signature
    
    def to_yolo(bbox):
        x, y, w, h = bbox
        cx = (x + w/2) / WIDTH
        cy = (y + h/2) / HEIGHT
        nw = w / WIDTH
        nh = h / HEIGHT
        return cx, cy, nw, nh
        
    ncx, ncy, nw, nh = to_yolo(nik_bbox)
    scx, scy, sw, sh = to_yolo(sig_bbox)
    
    with open(os.path.join(LABELS_DIR, f"{filename}.txt"), "w") as f:
        f.write(f"0 {ncx:.6f} {ncy:.6f} {nw:.6f} {nh:.6f}\n")
        f.write(f"1 {scx:.6f} {scy:.6f} {sw:.6f} {sh:.6f}\n")

if __name__ == "__main__":
    print(f"Generating {NUM_SAMPLES} synthetic KTPs...")
    for i in range(NUM_SAMPLES):
        generate_synthetic_ktp(i)
    print("Done. Check 'dataset/' folder.")
