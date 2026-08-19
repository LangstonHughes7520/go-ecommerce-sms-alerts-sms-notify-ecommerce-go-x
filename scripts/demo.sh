#!/bin/sh
set -eu

curl --fail-with-body \
  --request POST \
  --header 'Content-Type: application/json' \
  --data '{"order_id":"A-42","customer":"Mina","phone":"+15550100","stage":"checkout"}' \
  http://localhost:8080/order-alerts
