# Resizing

`WithoutEnlargement`, `WithoutReduction`, `Gravity`, `Focus`, `Kernel`, and `Background` change the previous geometry step when there is one. Otherwise they apply to the next one.

| Method | Result |
| --- | --- |
| `Resize(w, 0)` or `ResizeWidth` | Width `w`, aspect kept. |
| `Resize(0, h)` or `ResizeHeight` | Height `h`, aspect kept. |
| `Resize(w, h)` and `Fit` | Inside the box. One side may be shorter. |
| `Contain` | `Fit`, then pad to the exact box. |
| `Cover` | Fill the box and crop. `Focus(x, y)` uses fractions in 0..1. `Gravity` is the named form. |
| `Fill` and `Stretch` | Exact box. Aspect is not kept. |
| `Thumbnail` | `Fit` that does not enlarge. A leading thumbnail of a still JPEG, PNG, or BMP uses libvips shrink-on-load. |
| `SmartCrop` | Attention crop. After `Thumbnail`, `Fit`, or `Cover`, it uses that box. Alone, it crops a square. |
| `Crop` / `Extract` | Rectangle inside the frame. |
| `Pad` | Pixels on every side. |
| `Extend` | Place the image on a larger canvas. |
| `Trim` | Drop a flat border. Threshold is 0..255. |
| `Scale` | Factor, 1 is unchanged. |
| `Zoom` | Integer pixel repeat. |
| `Rotate` | Degrees clockwise. Multiples of 90 do not resample. |
| `Flip` | Vertical mirror. |
| `Flop` / `Mirror` | Horizontal mirror. |
| `Transpose` | 90 degrees clockwise, then a horizontal mirror. |

The default kernel is Lanczos3. The default pad color is opaque white.

Animated frames stay in the libvips page strip. `Resize` uses the existing page-height handling. A fused thumbnail is only used for still JPEG, PNG, and BMP so a GIF is not reduced to one frame by the loader.
