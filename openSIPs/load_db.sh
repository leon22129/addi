#!/bin/bash

kamctl dispatcher rmip  '10.140.0.%' 1
kamctl dispatcher rmip  'ttec%' 2

sudo kamctl dispatcher add 3 sip:ttecengage-addi-7eb42gr-prod-ujet2.sip.ashburn.twilio.com 3 0 ' ' 'ADDI-TWILIO1'
sudo kamctl dispatcher add 3 sip:ttecengage-addi-7eb42gr-prod-ujet2.sip.umatilla.twilio.com 3 0 ' ' 'ADDI-TWILIO2'

sudo kamctl dispatcher reload
