package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "image"
    "image/color"
    "image/draw"
    "image/jpeg"
    "image/png"
    "io"
    "log"
    "mime/multipart"
    "net/http"
    "os"
    "time"

    "github.com/disintegration/imaging"
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/logger"
)

// Config
var (
    InferenceURL = os.Getenv("INFERENCE_URL")
)

// InferenceResponse matches the Python API response
type InferenceResponse struct {
    Detections []Detection `json:"detections"`
}

type Detection struct {
    Class  string    `json:"class"` // "nik" or "signature"
    BBox   []int     `json:"bbox"`  // [x, y, w, h]
    Conf   float64   `json:"conf"`
}

func main() {
    if InferenceURL == "" {
        InferenceURL = "http://localhost:5000/detect" // Default for local dev
    }

    app := fiber.New(fiber.Config{
        BodyLimit: 10 * 1024 * 1024, // 10MB limit
    })

    app.Use(logger.New())

    app.Get("/", func(c *fiber.Ctx) error {
        return c.SendString("DocAnonymizer Gateway Running")
    })

    app.Post("/v1/anonymize", handleAnonymize)

    log.Fatal(app.Listen(":8080"))
}

func handleAnonymize(c *fiber.Ctx) error {
    // 1. Parse File
    file, err := c.FormFile("image")
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Image required"})
    }

    src, err := file.Open()
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to open file"})
    }
    defer src.Close()

    // Read bytes for multiple uses (Inference + processing)
    fileBytes, err := io.ReadAll(src)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to read file"})
    }

    // 2. Validate Magic Bytes (Simple check)
    contentType := http.DetectContentType(fileBytes)
    if contentType != "image/jpeg" && contentType != "image/png" {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Only JPEG or PNG allowed"})
    }

    // 3. Call Inference Service
    detections, err := callInferenceService(fileBytes, file.Filename)
    if err != nil {
        log.Printf("Inference Error: %v", err)
        return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "AI Inference failed"})
    }

    // 4. Process Image (Redact)
    processedBytes, err := redactImage(fileBytes, detections, contentType)
    if err != nil {
        log.Printf("Processing Error: %v", err)
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to process image"})
    }

    // 5. Return Result
    c.Set("Content-Type", contentType)
    // Add metadata header
    c.Set("X-Detections-Count", fmt.Sprintf("%d", len(detections)))
    return c.Send(processedBytes)
}

func callInferenceService(imgData []byte, filename string) ([]Detection, error) {
    body := &bytes.Buffer{}
    writer := multipart.NewWriter(body)
    part, err := writer.CreateFormFile("file", filename) // Form field 'file' matches Python FastAPI
    if err != nil {
        return nil, err
    }
    part.Write(imgData)
    writer.Close()

    req, err := http.NewRequest("POST", InferenceURL, body)
    if err != nil {
        return nil, err
    }
    req.Header.Set("Content-Type", writer.FormDataContentType())

    client := &http.Client{Timeout: 10 * time.Second}
    resp, err := client.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != 200 {
        return nil, fmt.Errorf("status code %d", resp.StatusCode)
    }

    var result InferenceResponse
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }

    return result.Detections, nil
}

func redactImage(imgData []byte, detections []Detection, contentType string) ([]byte, error) {
    // Decode
    img, _, err := image.Decode(bytes.NewReader(imgData))
    if err != nil {
        return nil, err
    }

    // Convert to NRGBA for drawing
    src := imaging.Clone(img)

    for _, d := range detections {
        x, y, w, h := d.BBox[0], d.BBox[1], d.BBox[2], d.BBox[3]
        rect := image.Rect(x, y, x+w, y+h)
        
        // 1. Crop
        subImg := imaging.Crop(src, rect)
        
        // 2. Blur (High Sigma for irreversibility)
        blurred := imaging.Blur(subImg, 20.0)
        
        // 3. Paste back
        draw.Draw(src, rect, blurred, image.Point{}, draw.Over)

        // debugging: draw a red border? No, user wants privacy.
    }

    // Encode
    buf := new(bytes.Buffer)
    if contentType == "image/png" {
        err = png.Encode(buf, src)
    } else {
        err = jpeg.Encode(buf, src, &jpeg.Options{Quality: 90})
    }
    
    if err != nil {
        return nil, err
    }

    return buf.Bytes(), nil
}

