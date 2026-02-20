package XServer

import "github.com/rs/zerolog/log"

// Enhanced shutdown with metrics cleanup
func (s *TranslationServer) GracefulShutdownWithMetrics() {
	log.Info().Msg("Starting graceful shutdown...")

	// Shutdown metrics integration
	if s.metricsCollector != nil {
		s.metricsCollector.Shutdown()
	}

	// Stop network metrics collection
	if s.networkMetricsCollector != nil {
		s.networkMetricsCollector.Stop()
	}

	// Close all active calls
	for callID, call := range s.Calls {
		if call != nil {
			log.Info().Str("callID", callID).Msg("Closing call during shutdown")
			call.Close()
		}
	}

	// Close SIP components
	if s.SIPServer != nil {
		log.Info().Msg("Shutting down SIP server")
		s.SIPServer.Close()
	}

	if s.SIPClient != nil {
		log.Info().Msg("Shutting down SIP client")
		s.SIPClient.Close()
	}

	if s.SIPUserAgent != nil {
		log.Info().Msg("Shutting down SIP user agent")
		s.SIPUserAgent.Close()
	}

	log.Info().Msg("Graceful shutdown completed")
}
