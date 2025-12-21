# Lab 6: Store files

A file goes into the object store and comes back unchanged.

## Key points

- The object store cuts a file into small messages. A file can be larger than the message limit of 1 MB.
- Name, size and checksum are stored next to the data.
- The script compares the checksums of both files.

## Output

```text
Uploading 'out/sample.txt' (61 bytes) as 'my-text-blob'...
Upload Complete!
Downloading 'my-text-blob' to 'out/copy.txt'...
Download Complete: 61 bytes (Meta Size: 61)
OK: both files have the same checksum.
```

## Notes

The checksum shows that the copy is identical. It does not protect the file: everybody who reaches the server can
replace it.
