# Curl examples

Create:
curl -i -X POST http://localhost:8080/api/v1/companies \
  -H "Content-Type: application/json" \
  -d '{"name":"ACME Ltda","registration_number":"12.345.678/0001-90","address":"Rua A"}'

List:
curl -i http://localhost:8080/api/v1/companies

Get:
curl -i http://localhost:8080/api/v1/companies/<id>

Update:
curl -i -X PUT http://localhost:8080/api/v1/companies/<id> -H "Content-Type: application/json" -d '{"name":"New","registration_number":"12","address":"X"}'

Delete:
curl -i -X DELETE http://localhost:8080/api/v1/companies/<id>
