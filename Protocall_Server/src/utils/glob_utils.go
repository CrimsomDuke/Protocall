
package utils

import (
    "crypto/rand"
    "math/big"
)

const letterBytes = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func GenerateCallCode(length int) (string, error) {
    result := make([]byte, length)
    for i := range result {
        num, err := rand.Int(rand.Reader, big.NewInt(int64(len(letterBytes))))
        if err != nil {
            return "", err
        }
        result[i] = letterBytes[num.Int64()]
    }
    return string(result), nil
}
