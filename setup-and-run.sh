#!/usr/bin/env bash
cd front && npm install
cd ..

(trap 'kill 0' SIGINT; cd back-MS && go run . & cd.. & cd front && npm start)