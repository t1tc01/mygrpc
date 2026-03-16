# Step 1

Write C:\Users\hoang.phan1\code\mygrpc\proto\hello.proto

# Step 2 
```
    C:\Users\hoang.phan1\code\mygrpc\protoc.exe --proto_path=proto \
       --go_out=gen --go_opt=paths=source_relative \
       --go-grpc_out=gen --go-grpc_opt=paths=source_relative \
       proto/hello.proto
```