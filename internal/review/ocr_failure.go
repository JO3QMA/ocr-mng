package review

import (
	"fmt"

	"github.com/jo3qma/ocr-mng/internal/ocr"
)

// ocrFailureError builds the stored Review Run error from OCR CLI output and parsed JSON.
func ocrFailureError(result ocr.Result, ocrErr error) error {
	var err error
	switch {
	case ocrErr != nil:
		err = fmt.Errorf("ocr review: %w", ocrErr)
	case len(result.Warnings.Actionable()) > 0:
		err = fmt.Errorf("ocr review completed with %d warning(s)", len(result.Warnings.Actionable()))
	case result.Failed():
		if msg := ocr.AugmentReviewErrorMessage("", result); msg != "" {
			err = fmt.Errorf("ocr review: %s", msg)
		} else {
			err = fmt.Errorf("ocr review completed with status %q", result.Status)
		}
	default:
		return nil
	}
	msg := ocr.AugmentReviewErrorMessage(err.Error(), result)
	if msg == err.Error() {
		return err
	}
	return fmt.Errorf("%s", msg)
}