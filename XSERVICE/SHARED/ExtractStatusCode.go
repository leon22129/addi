package shared

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go/aws/awserr"
	"github.com/aws/aws-sdk-go/service/polly"
	"github.com/aws/aws-sdk-go/service/translate"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ExtractGoogleStatusCode(err error) int {
	if s, ok := status.FromError(err); ok {
		switch s.Code() {
		case codes.OK:
			return 200
		case codes.InvalidArgument, codes.OutOfRange, codes.FailedPrecondition:
			return 400
		case codes.Unauthenticated:
			return 401
		case codes.PermissionDenied:
			return 403
		case codes.NotFound:
			return 404
		case codes.AlreadyExists:
			return 409
		case codes.ResourceExhausted:
			return 429
		case codes.Canceled, codes.Aborted:
			return 499
		case codes.Internal, codes.Unknown, codes.DataLoss:
			return 500
		case codes.Unimplemented:
			return 501
		case codes.Unavailable:
			return 503
		case codes.DeadlineExceeded:
			return 504
		default:
			return 500
		}
	}
	return 0
}

func ExtractAWSTranslationStatusCode(err error) int {
	if awsErr, ok := err.(awserr.Error); ok {
		switch awsErr.Code() {
		case translate.ErrCodeDetectedLanguageLowConfidenceException, translate.ErrCodeInvalidFilterException,
			translate.ErrCodeInvalidParameterValueException, translate.ErrCodeInvalidRequestException,
			translate.ErrCodeTextSizeLimitExceededException, translate.ErrCodeTooManyTagsException,
			translate.ErrCodeUnsupportedDisplayLanguageCodeException, translate.ErrCodeUnsupportedLanguagePairException:
			return 400
		case translate.ErrCodeResourceNotFoundException:
			return 404
		case translate.ErrCodeConcurrentModificationException, translate.ErrCodeConflictException:
			return 409
		case translate.ErrCodeLimitExceededException, translate.ErrCodeTooManyRequestsException:
			return 429
		case translate.ErrCodeInternalServerException:
			return 500
		case translate.ErrCodeServiceUnavailableException:
			return 503
		default:
			return 500
		}
	}

	return 0
}

func ExtractAWSTTSStatusCode(err error) int {
	if awsErr, ok := err.(awserr.Error); ok {
		switch awsErr.Code() {
		case polly.ErrCodeTextLengthExceededException, polly.ErrCodeInvalidSampleRateException,
			polly.ErrCodeInvalidSsmlException, polly.ErrCodeMarksNotSupportedForFormatException,
			polly.ErrCodeEngineNotSupportedException, polly.ErrCodeInvalidLexiconException,
			polly.ErrCodeInvalidNextTokenException, polly.ErrCodeInvalidS3BucketException,
			polly.ErrCodeInvalidS3KeyException, polly.ErrCodeInvalidSnsTopicArnException,
			polly.ErrCodeInvalidTaskIdException, polly.ErrCodeLanguageNotSupportedException,
			polly.ErrCodeLexiconSizeExceededException, polly.ErrCodeMaxLexemeLengthExceededException,
			polly.ErrCodeMaxLexiconsNumberExceededException, polly.ErrCodeSsmlMarksNotSupportedForTextTypeException,
			polly.ErrCodeUnsupportedPlsAlphabetException, polly.ErrCodeUnsupportedPlsLanguageException:
			return 400
		case polly.ErrCodeLexiconNotFoundException, polly.ErrCodeSynthesisTaskNotFoundException:
			return 404
		case polly.ErrCodeServiceFailureException:
			return 500
		default:
			return 500
		}
	}

	return 0
}

func ExtractDeepLStatusCode(err error) int {
	var statusCode int

	// extract status from fmt.Errorf("%d - %s", statusCode, statusText) type errors
	fmt.Sscanf(err.Error(), "%d", &statusCode)

	// If no status code was found from Sscanf, check specific error message substrings
	if statusCode == 0 {
		errorCodes := map[string]int{
			"error encoding request data":    400,
			"error setting translate option": 404,
			"error creating request":         500,
		}

		for msg, code := range errorCodes {
			if strings.Contains(err.Error(), msg) {
				return code
			}
		}
	}

	return statusCode
}
