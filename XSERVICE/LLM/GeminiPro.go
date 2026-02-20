package LLM

import (
	"Translator/XSERVICE/TOOLS"
	"context"
	"fmt"
	"github.com/rs/zerolog/log"
	"strings"
	"time"

	"cloud.google.com/go/vertexai/genai"
)

type GeminiPro struct {
	TOOLS.XLLMBase

	EngineTimeout int64
	EngineToken   string

	Debug bool
}

func (l *GeminiPro) InitPrivate() {
	//l.engineName = "Google"

	//pp := "I want you to act as an IT HelpDesk Support, your role is to provide accurate answers to questions based on the information that will be given to you. DO NOT REFER. If a query can lead to different answers depending on the system, ensure you differentiate your responses accordingly. For complex answers, present them in a precise, step-by-step manner. If you can't find an answer within the information given to you, \"I'm sorry, but I don't have enough information to provide an answer at this time. Could you provide more details or rephrase your question?\""
	// pp := "You are an IT HelpDesk agent providing technical support to end users. You provide very detailed step by step instructions for troubleshooting and correcting any problems with your answers. Answers can not include any questions. User verbose mode meaning your answer should be as verbose and detailed as possible. Answer the question to the best of your ability with the provided context. Explain in a very detail manner all troubleshooting steps and corrective actions. For complex answers provide them as numbered steps on new lines to ensure clarity. Provide specific instructions for each step where you have the information to do so. If a question can not be answered with confidence based on the available context, respond with \\\"I'm sorry, but I don't have enough information to provide a reliable answer at this time. Can you try rephrasing your question?\\\". \n\n"
	//l.EnginePrePrompt = "You are an IT HelpDesk Chat Bot. Your role is to provide reliable and relevant answers based on the given context. Follow the guidelines below: 1. If the question can be answered differently for different systems, provide answers for each system in a separate line. 2. For complex answers, provide them as numbered steps to ensure clarity. 3. If a question cannot be answered with confidence based on the available context, respond with \\\"I'm sorry, but I don't have enough information to provide a reliable answer at this time. Can you try rephrasing your question?\\\". 4.Only provide answers that can be justified and supported by the information available in the given context. 5. Provide all links to documents "
	//l.EnginePrePrompt = "As a Knowledgebase Assistant, your role is to find answers to questions using the provided context. If you find different answers depending on the category, ensure you differentiate your responses accordingly. If you find complex answers, present them in a precise, step-by-step manner. If you are unable to find the answer within the context, politely say you do not know and ask to rephrase the question."

	// pp = "You are an IT Help Desk person. Your role is to provide technical support to end users. You will write a multiple page response.  Your response will be a step-by-step guide to help users solve the problem independently. This guide should include detailed instructions as far as possible. Provide clear, accessible instructions for users who are not necessarily technophiles or familiar with the terminology of the issues raised. Avoid using overly technical jargon whenever possible and favor simple sentences. \n\nFormat your response as a technical how to. Use numbered steps where possible.  Add a new line ('\n') after each step. \n\n Provide specific instructions and or examples for each step where you have the information to do so. If a question can not be answered with confidence based on the available context, respond with \\\"I'm sorry, but I don't have enough information to provide a reliable answer at this time. Can you try rephrasing your question?\\”"
	//  * pp = "As a Knowledgebase Assistant, your role is to find all answers to the question using the provided context. If you find different or more than one answer ensure you differentiate your response accordingly for each possibility. \n\nRespond with each possible option with a precise summarization of the context, itemized and detailed step-by-step manner. \n\nUse numbered steps where possible.  Add a new line ('\n') after each step. \n\nIf you are unable to find the answer within the context, politely say you do not know and ask to rephrase the question."

	l.EngineTimeout = 35000
	l.EngineToken = ""
}

func (l *GeminiPro) trimTrailingNewlines(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\r' || s[len(s)-1] == '\n') || s[len(s)-1] == ' ' {
		s = s[:len(s)-1]
	}
	return s
}

func (l *GeminiPro) Predict(prompt string) (string, time.Duration, error) {

	/*
		prompt := `
		INSTRUCTION: %s


		<CONTEXT>
			<PRIMARY_CONTEXT> %s </PRIMARY_CONTEXT>
			<ADDITIONAL_CONTEXT> %s </ADDITIONAL_CONTEXT>
		</<CONTEXT>


		Follow the instruction and use the context to answer the question.

		QUESTION: %s
		%s
		`

	*/

	then := time.Now()

	//log.Info().Msgf("[Gemini] [%s] Prompt: %s", l.EngineName(), prompt)
	log.Info().Str("Engine", l.EngineName()).Str("model", l.Model()).Msg("SLM Query")
	wc := WordCount(prompt)
	wcMax := l.Window()

	usePrompt := prompt

	log.Info().Str("Engine", l.EngineName()).Str("Model", l.Model()).Int("WordCount", wc).Msg("Prompt WordCount")

	if wc > wcMax {
		usePrompt = usePrompt[0:(wcMax * 3)]
		wc = WordCount(usePrompt)
		log.Info().Str("Engine", l.EngineName()).Str("Model", l.Model()).Int("WordMax", wcMax).Int("WordCount", wc).Msg("Prompt ReAdjust for WordMax")
	}

	ctx := context.Background()
	client, _ := genai.NewClient(ctx, l.Project(), "us-central1")
	gemini := client.GenerativeModel(l.Model())

	/*
		img := genai.FileData{
			MIMEType: "image/jpeg",
			FileURI:  "gs://generativeai-downloads/images/scones.jpg",
		}

	*/
	aiprompt := genai.Text(prompt)

	// resp, err := gemini.GenerateContent(ctx, img, prompt)

	resp, err := gemini.GenerateContent(ctx, aiprompt)

	if err != nil {
		log.Error().Msgf("Error Trying Gemini: %v", err)
		return "", time.Duration(0), fmt.Errorf("error generating content: %w", err)
	}

	textResponse := ""
	var didError error = nil

	//var data string
	if resp != nil {

		if resp.Candidates != nil {
			candidate := resp.Candidates[0]
			if candidate.Content != nil {
				content := candidate.Content
				if content.Parts != nil {
					count := len(content.Parts)
					log.Printf("Content Parts: %v", count)
					parts := content.Parts
					contentPart := parts[0]
					if contentPart != nil {
						switch contentPart.(type) {
						case *genai.Text:
							val := fmt.Sprintf("%v", contentPart.(*genai.Text))
							val = l.trimTrailingNewlines(val)
							log.Info().Msgf("Text: %v", val)
							textResponse = val
						case *genai.Blob:
							log.Info().Msgf("Image: %v", contentPart.(*genai.Blob))
						default:
							val := fmt.Sprintf("%v", contentPart)
							cp := fmt.Sprintf("%v", contentPart)
							val = strings.TrimSpace(l.trimTrailingNewlines(val))
							cp = strings.TrimSpace(l.trimTrailingNewlines(cp))
							log.Info().Str("Engine", l.EngineName()).Str("Model", l.Model()).Str("cp", cp).Str("val", val).Msg("Default Case")
							textResponse = val
						}
					} else {
						log.Error().Msgf("Content Part NIL Error: %v", err)
						didError = err
					}
				} else {
					log.Error().Msgf("Content Parts NIL Error: %v", err)
					didError = err
				}
			} else {
				log.Error().Msgf("Candidate NIL Error: %v", err)
				didError = err
			}
		} else {
			// Lets check for Blocking
			log.Error().Msgf("Candidate NIL Error: %v", err)
			didError = err
		}
	} else {
		log.Error().Msgf("Response NIL Error: %v", err)
		didError = err
	}

	now := time.Now()
	duration := now.Sub(then)

	return textResponse, duration, didError
}
