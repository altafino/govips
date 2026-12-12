# Metadata

`Info` and `Metadata` load the header and do not run geometry. `Info` also returns EXIF, which GPS keys were present, ICC and IPTC flags, page and frame counts, delays, loop, and resolution. Pixel access is not required for width, height, and orientation on the usual loaders.

The default is to keep metadata. `StripMetadata` drops it at encode time. `KeepICC` and `KeepEXIF` after a strip retain only those families, on libvips 8.15 or newer (`ForeignKeep`). `KeepMetadata` restores the default. `StripGPS` deletes EXIF fields whose names contain "GPS" and leaves the rest of the policy.

`AutoOrient` runs autorotate and then removes the orientation tag. A later `KeepEXIF` therefore cannot rotate the pixels a second time.
