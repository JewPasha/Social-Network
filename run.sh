#!/usr/bin/env bash

(trap 'kill 0' SIGINT; cd back-MS && go run . & cd.. & cd front && npm start)