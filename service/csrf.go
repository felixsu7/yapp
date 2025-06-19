package service

//
// import (
// 	// "encoding/base64".
// 	"errors"
// 	// "strings".
// )
//
//nolint:lll
// See: https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html#alternative-using-a-double-submit-cookie-pattern
//
// var (
// 	ErrInvalidCSRF = errors.New("invalid csrf token")
// 	ErrEmptySecret = errors.New("empty secret")
// )
//
//
// func generateCSRFToken(secret []byte, sessionToken string) (string, error) {
// 	if len(secret) == 0 {
// 		return "", ErrEmptySecret
// 	}
//
// 	salt := rand.Text() // This may be overkill...
//
// 	sessionTokenLen := strconv.Itoa(len(sessionToken))
// 	stringedSaltLen := strconv.Itoa(len(salt))
//
// 	payload := sessionTokenLen + "%" + sessionToken + "$" + stringedSaltLen + "&" + salt
//
// 	hasher := hmac.New(sha256.New, secret)
//
// 	_, err := hasher.Write([]byte(payload))
// 	if err != nil {
// 		return "", err
// 	}
//
// 	mac := hasher.Sum(nil)
// 	mac = append(mac, byte('.'))
// 	mac = append(mac, []byte(salt)...)
//
// 	var buf bytes.Buffer
// 	encoder := base64.NewEncoder(base64.RawURLEncoding.Strict(), &buf)
//
// 	_, err = encoder.Write(mac)
// 	if err != nil {
// 		return "", err
// 	}
//
// 	err = encoder.Close()
// 	if err != nil {
// 		return "", err
// 	}
//
// 	return buf.String(), nil
// }
//
// func validateCSRFToken(secret []byte, sessionToken, csrfToken string) error {
// 	if len(secret) == 0 {
// 		return ErrEmptySecret
// 	}
//
// 	r := strings.NewReader(csrfToken)
// 	decoder := base64.NewDecoder(base64.RawURLEncoding.Strict(), r)
// 	decoded, err := io.ReadAll(decoder)
// 	if err != nil {
// 		return err
// 	}
//
// 	// Since salt *should not* contain a dot, separating from the right is essential.
// 	// Since the hash could contain a dot, just making sure.
// 	splitted := bytes.Split(decoded, []byte{'.'})
// 	receivedMAC := bytes.Join(splitted[:len(splitted)-1], nil)
// 	salt := string(splitted[len(splitted)-1])
//
// 	sessionTokenLen := strconv.Itoa(len(sessionToken))
// 	stringedSaltLen := strconv.Itoa(len(salt))
//
// 	payload := sessionTokenLen + "%" + sessionToken + "$" + stringedSaltLen + "&" + salt
//
// 	hasher := hmac.New(sha256.New, secret)
//
// 	_, err = hasher.Write([]byte(payload))
// 	if err != nil {
// 		return err
// 	}
//
// 	expectedMAC := hasher.Sum(nil)
// 	if !hmac.Equal(receivedMAC, expectedMAC) {
// 		return ErrInvalidCSRF
// 	}
//
// 	return nil
// }
