package sdkbackend

import (
	"context"
	"crypto/sha256"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
)

// AlgorithmSHA256LeadingZeroBitsV1 matches plaidly-api's
// internal/pow.AlgorithmSHA256LeadingZeroBitsV1 exactly: the only
// proof-of-work algorithm the server issues today.
const AlgorithmSHA256LeadingZeroBitsV1 = "sha256-leading-zero-bits-v1"

// defaultMaxIterations bounds the brute-force search so a pathological or
// corrupted difficulty can't hang forever; it's large enough that any
// difficulty plaidly-api actually issues today (REGISTRATION_POW_DIFFICULTY_BITS,
// default 20, expected ~2^20 iterations) resolves in well under a second.
const defaultMaxIterations = 20_000_000

type ProofOfWorkSolver struct{}

func NewProofOfWorkSolver() ProofOfWorkSolver { return ProofOfWorkSolver{} }

// Solve is pure local computation: no network call. It brute-forces a
// counter-derived nonce until sha256(challenge + ":" + nonce) has at least
// Difficulty leading zero bits, exactly matching plaidly-api's
// internal/pow.Verify (challenge and nonce joined by a literal colon, then
// SHA-256'd; leading zero bits counted as full zero bytes times 8 plus a
// bitmask scan of the first nonzero byte).
func (ProofOfWorkSolver) Solve(ctx context.Context, in apiclient.SolveProofOfWorkInput) (*apiclient.ProofOfWorkSolution, apiclient.Meta, error) {
	meta := apiclient.Meta{RequestID: uuid.New().String(), RequestIDSource: "client"}

	algorithm := in.AlgorithmVersion
	if algorithm == "" {
		algorithm = AlgorithmSHA256LeadingZeroBitsV1
	}
	if algorithm != AlgorithmSHA256LeadingZeroBitsV1 {
		return nil, meta, apierror.Validation("unsupported proof-of-work algorithm_version: " + algorithm)
	}
	if in.Challenge == "" {
		return nil, meta, apierror.Validation("challenge is required")
	}
	if in.Difficulty < 1 || in.Difficulty > 64 {
		return nil, meta, apierror.Validation("difficulty must be between 1 and 64 leading zero bits")
	}

	maxIterations := in.MaxIterations
	if maxIterations <= 0 {
		maxIterations = defaultMaxIterations
	}

	start := time.Now()
	prefix := in.Challenge + ":"
	for i := int64(0); i < maxIterations; i++ {
		if i%4096 == 0 {
			select {
			case <-ctx.Done():
				return nil, meta, apierror.FromContextErr(ctx.Err())
			default:
			}
		}
		nonce := strconv.FormatInt(i, 36)
		sum := sha256.Sum256([]byte(prefix + nonce))
		if leadingZeroBits(sum[:]) >= int(in.Difficulty) {
			return &apiclient.ProofOfWorkSolution{
				Nonce:            nonce,
				AlgorithmVersion: algorithm,
				Iterations:       i + 1,
				ElapsedMS:        time.Since(start).Milliseconds(),
			}, meta, nil
		}
	}
	return nil, meta, apierror.Timeout("proof-of-work solve did not converge within " + strconv.FormatInt(maxIterations, 10) + " iterations; the server-issued difficulty may be unreasonably high")
}

// leadingZeroBits counts leading zero bits in sum, matching
// plaidly-api's internal/pow.leadingZeroBits: full zero bytes count 8 bits
// each, then a 0x80-downward bitmask scan of the first nonzero byte.
func leadingZeroBits(sum []byte) int {
	count := 0
	for _, b := range sum {
		if b == 0 {
			count += 8
			continue
		}
		for mask := byte(0x80); mask > 0; mask >>= 1 {
			if b&mask != 0 {
				return count
			}
			count++
		}
	}
	return count
}
