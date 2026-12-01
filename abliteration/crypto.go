// Chiffrement asymétrique (T1573.002) :
// L'agent fournit sa clé publique ECDSA au premier contact (enrolment),
// puis signe ses résultats ; le serveur signe ses tâches.
package protocol

import "crypto/ecdsa"

type Enrollment struct {
	SessionID string `json:"sid"`
	PubKeyPEM string `json:"pub"` // clé publique de l'agent
}

// VerifyAgentResult valide la signature d'un résultat reçu.
// (implémentation : x509.MarshalPKIXPublicKey pour parser, ecdsa.VerifyASN1 pour vérifier)
func VerifyAgentResult(result TaskResult, sig []byte, agentPub *ecdsa.PublicKey) bool {
	panic("TODO: ecdsa.VerifyASN1(agentPub, hash(result), sig)")
}
