# Scalability and cost

The measurements and calculations behind the README's [function size and scale](../README.md#function-size-and-scale-measured-rather-than-guessed) decision.

The predictions below are calculations from stated assumptions. They are not load-test results. The number that drives them, the average time a request spends in the function, is taken as 50 ms: a deliberately pessimistic figure, about ten times the measured warm average (see [Function size](#function-size)), so the concurrency figures are upper estimates.

## Load model

One quiz is about **14 requests**: 1 start, 12 answers, 1 complete (a resume or the FHIR download adds a request). Every one of them writes to DynamoDB.

Little's law gives the number of requests in flight: `concurrency = arrival rate x time in the function`. With an assumed average of **50 ms** per request:

| Scenario | Sessions | Requests per second (average in the window) | Concurrent executions (50 ms each) |
|---|---|---|---|
| Review of the demo | 100 in an hour | 0.4 | about 0.02 |
| Steady use | 1,000 a day | 0.16 | about 0.01 |
| Busy hour | 1,000 in an hour | 3.9 | about 0.2 |
| Campaign spike | 10,000 in 10 minutes | 233 | about 12 |

Real arrivals are burstier than an average over the window, so treat these as lower bounds; the first three have enormous headroom.

## Where it breaks first

The architecture does not break first; an account quota does. **The new-account Lambda concurrency cap of 10 was confirmed on this account.** The campaign-spike scenario needs about 12, so it **would throttle**. The mitigation is a **quota increase to 1,000, with no code change**. The cap is deliberately not raised for the demo ([ADR: concurrency cap](adr/not-raising-the-lambda-concurrency-cap.md)); the stack alarms on the function's `Throttles` metric.

A second limit sits in front of it, and is worth stating plainly: the HTTP API throttles at **50 requests per second with a burst of 100** (`ThrottlingRateLimit` and `ThrottlingBurstLimit` in `infra/template.yaml`), as abuse protection. The route is a single catch-all, so the limit applies to all traffic, and the spike scenario (233 requests per second) would reach it before it reaches the Lambda cap. Raising it is also configuration (two numbers in the template), not Go code. Both limits would have to be raised for a real campaign.

## The other parts

- **DynamoDB.** On-demand, so there is no capacity to size. Keys are random 128-bit IDs, so load spreads evenly across partitions. A partition serves up to 1,000 write units and 3,000 read units per second ([AWS documentation](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/bp-partition-key-design.html)); the spike is about 230 write requests a second, roughly 530 write units a second at the sizes assumed below, which would fit even on one partition.
- **Cold starts.** Each new concurrent instance starts once. The Go binary is static and small, on arm64 `provided.al2023`, the supported route for Go on Lambda. Measured at about 260 ms for the first request on a new instance, with priming (see [Function size](#function-size)). No provisioned concurrency is used: it would cost while idle and the concurrency cap would not allow reserving any.
- **API throttling as abuse protection.** The same limit that caps a flood caps its cost and the pressure on DynamoDB.

## Function size

The API function runs at **128 MB** on arm64, chosen by measurement with [AWS Lambda Power Tuning](https://github.com/alexcasalboni/aws-lambda-power-tuning): 50 warm invocations of `POST /v1/sessions` at each size.

**Warm requests are I/O-bound.** The average was about **4.7 ms at every size from 128 to 1024 MB**: the time goes to the DynamoDB call, not to CPU. More memory buys no speed, so the smallest size is the cheapest, at about $0.12 of Lambda duration per million sessions (see [Cost](#cost)).

**The cold path told a different story.** The first request on a new instance (one sample per size, so indicative rather than statistical):

| Memory | Init | First request | Cold path |
|---|---|---|---|
| 128 MB | ~90 ms | 1,515 ms | ~1,600 ms |
| 256 MB | ~90 ms | 561 ms | ~650 ms |
| 512 MB | ~90 ms | 287 ms | ~380 ms |
| 1024 MB | ~90 ms | 158 ms | ~250 ms |
| **128 MB, primed** | **215 ms** | **42 ms** | **~257 ms** |

The slow first request is the DynamoDB connection being set up (TLS handshake, credentials, SDK warm-up), which is CPU-bound, and CPU scales with memory. Lambda's init phase is not throttled the same way, so the function now makes one cheap `GetItem` during init (`prime` in `backend/cmd/api/main.go`, bounded to 2 seconds, failure only logged). Priming took 104 ms of the 215 ms init, and the first request dropped to 42 ms.

**Result:** 128 MB with priming has the cold path of 1024 MB without it, at an eighth of the warm cost. The exporter stays at 256 MB: it runs asynchronously, so nobody waits on its cold start.

## Cost

Formula, per session: `14 x (API Gateway request) + 14 x (Lambda request) + 14 x (average duration x memory) x (price per GB-second) + (DynamoDB write units x price) + (DynamoDB read units x price)`. Not counted: CloudFront, S3, KMS requests, CloudWatch Logs, X-Ray, data transfer, and the free tiers.

Unit prices, as shown on the AWS pricing pages on 18 Dec 2026 (the pages showed **US East (N. Virginia)** list prices; eu-central-1 can differ, so check the page for the region before using them):

| Service | Unit price | Source |
|---|---|---|
| API Gateway HTTP API | $1.00 per million requests (first 300 million a month) | [pricing](https://aws.amazon.com/api-gateway/pricing/) |
| Lambda, arm64 | $0.20 per million requests; $0.0000133334 per GB-second (first tier) | [pricing](https://aws.amazon.com/lambda/pricing/) |
| DynamoDB on-demand, Standard | $0.625 per million write request units; $0.125 per million read request units; $0.25 per GB-month storage; PITR $0.20 per GB-month; no charge for stream reads by a Lambda trigger | [pricing](https://aws.amazon.com/dynamodb/pricing/on-demand/) |
| CloudFront, S3, KMS, CloudWatch | not used in the estimate | [CloudFront](https://aws.amazon.com/cloudfront/pricing/), [S3](https://aws.amazon.com/s3/pricing/), [KMS](https://aws.amazon.com/kms/pricing/), [CloudWatch](https://aws.amazon.com/cloudwatch/pricing/) |

**ESTIMATE: about $39 per million sessions** (API Gateway 14.00, Lambda requests 2.80, Lambda duration 0.12, DynamoDB writes 20.00, DynamoDB reads 1.63), on these assumptions: 5 ms billed (the measured 4.7 ms, rounded up to Lambda's 1 ms billing) at 128 MB per request; about 32 write units per session (the start is a transaction of two items, billed at twice the rate; later writes are standard writes of an item assumed to average 2 KB, with a larger item at completion); about 13 read units per session (one strongly consistent read of an item under 4 KB per write request). The write size is the least certain input, and DynamoDB writes and API Gateway are the two big items. It is a planning figure, not an invoice. The fixed cost of an idle stack is dominated by the KMS key (about $1 a month, [`infra/README.md`](../infra/README.md)).
