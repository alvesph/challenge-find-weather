package https

import (
	"html/template"
	"net/http"
)

var page = `
<!DOCTYPE html>
<html>
<head>
    <title>Buscar Clima por CEP</title>
</head>
<body>
    <h2>Buscar Clima</h2>
    <form id="cepForm">
        CEP: <input type="text" id="cep" maxlength="8" required>
        <button type="submit">Buscar</button>
    </form>
    <div id="result"></div>
    <script>
        document.getElementById('cepForm').onsubmit = async function(e) {
            e.preventDefault();
            const cep = document.getElementById('cep').value;
            const res = await fetch('/buscar?cep=' + cep);
            const data = await res.json();
            let html = '';
            if (res.status === 200) {
                html = '<b>Temperatura:</b><br>' +
                    'Celsius: ' + data.temp_C + '<br>' +
                    'Fahrenheit: ' + data.temp_F + '<br>' +
                    'Kelvin: ' + data.temp_K;
            } else {
                html = '<b>Erro:</b> ' + data.message;
            }
            document.getElementById('result').innerHTML = html;
        }
    </script>
</body>
</html>
`

func RenderTemplate(w http.ResponseWriter, r *http.Request) {
	t := template.Must(template.New("page").Parse(page))
	t.Execute(w, nil)
}
