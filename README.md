# Image Hoarder Service

## Flow
```mermaid
graph TD;
  FindImages[Find Image Files] --> ExtractImageTask;
  subgraph ImageDetailsWorkerPool 
      subgraph ExtractImageTask[Extract Details Task]
          ReadImageAsHash[Read Image as Hash];
          ReadImageAsHash --> ExtractExifData[Extract Exif Data];
          ExtractExifData --> SaveToDB[Save to DB];    
          end
  end
    
```