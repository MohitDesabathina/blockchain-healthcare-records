# Dependencies

Go and Go protobuf use BSD-style licenses. Fabric Go chaincode, Fabric protos and gRPC use Apache-2.0. bbolt, React, React DOM and esbuild use MIT. Node.js includes third-party components documented in its distribution LICENSE. The package excludes installed runtimes, dependencies and compiled outputs. Keep their full notices when distributing installed software. Chrome, Docker and peer are separate tools.

go.mod, go.sum, package-lock.json, go.lock and node.lock identify dependency and runtime versions. docs/audit.json reports npm results. docs/go-audit.json and docs/go-after.json are the raw JSON streams before and after dependency updates. The latter has no finding whose first trace frame has a function. Other package and module metadata remain in the report.
