package d1store

import "robloxkit/cloudflare/runtime/d1driver"

// runBatch always executes through the D1 binding in production.
var runBatch = d1driver.Batch
