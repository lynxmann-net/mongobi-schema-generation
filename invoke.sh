#!/bin/zsh

curl -v "http://127.0.0.1:9000/2015-03-31/functions/function/invocations" -d @./input.json
