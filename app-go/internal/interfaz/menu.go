package interfaz

import (
	"app-go/internal/cliente"
	"app-go/internal/modelo"
	"bufio"
	"fmt"
	"os"
	"strings"
)

type VistaBandeja struct {
	Cliente *cliente.ClienteCorreo
	In      *bufio.Reader
}

func New(c *cliente.ClienteCorreo) *VistaBandeja { return &VistaBandeja{c, bufio.NewReader(os.Stdin)} }
func (v *VistaBandeja) leer(p string) string {
	fmt.Print(p)
	s, _ := v.In.ReadString('\n')
	return strings.TrimSpace(s)
}
func (v *VistaBandeja) Run() {
	for {
		fmt.Println("\n=== SISTEMA DE CORREOS INTERNOS ===\n1 Enviar correo\n2 Bandeja\n3 Buscar/filtrar\n4 Enviados\n5 Leer correo\n6 Marcar leído\n7 Eliminar correo\n8 Estadísticas (admin)\n9 Administración usuarios (admin)\n0 Salir")
		op := v.leer("Opción: ")
		switch op {
		case "1":
			var in struct {
				Destinatario string `json:"destinatario"`
				Asunto       string `json:"asunto"`
				Contenido    string `json:"contenido"`
			}
			in.Destinatario = v.leer("Correo destinatario: ")
			in.Asunto = v.leer("Asunto: ")
			in.Contenido = v.leer("Contenido: ")
			var out any
			v.result(v.Cliente.Solicitud("POST", "/correos", in, &out))
		case "2":
			v.listar("/bandeja")
		case "3":
			p := "?remitente=" + v.leer("Remitente (vacío omite): ") + "&asunto=" + v.leer("Asunto (vacío omite): ") + "&fecha=" + v.leer("Fecha AAAA-MM-DD (vacío omite): ") + "&leido=" + v.leer("Leído true/false (vacío omite): ")
			v.listar("/bandeja" + p)
		case "4":
			v.listar("/enviados")
		case "5":
			v.detalle(false)
		case "6":
			v.detalle(true)
		case "7":
			id := v.leer("ID: ")
			var out any
			v.result(v.Cliente.Solicitud("DELETE", "/correos/"+id, nil, &out))
		case "8":
			var x any
			v.result(v.Cliente.Solicitud("GET", "/estadisticas", nil, &x))
			fmt.Printf("%+v\n", x)
		case "9":
			v.admin()
		case "0":
			return
		default:
			fmt.Println("Opción inválida.")
		}
	}
}
func (v *VistaBandeja) result(e error) {
	if e != nil {
		fmt.Println("Error:", e)
	} else {
		fmt.Println("Operación completada.")
	}
}
func (v *VistaBandeja) listar(path string) {
	var a []modelo.Correo
	v.result(v.Cliente.Solicitud("GET", path, nil, &a))
	for _, c := range a {
		fmt.Printf("ID:%d | De:%s | Para:%s | %s | %s | Leído:%t\n", c.ID, c.Remitente, c.Destinatario, c.Asunto, c.Fecha.Format("2006-01-02 15:04"), c.Leido)
	}
}
func (v *VistaBandeja) detalle(leido bool) {
	id := v.leer("ID correo: ")
	path := "/correos/" + id
	if leido {
		path += "/leido"
		var x any
		v.result(v.Cliente.Solicitud("PATCH", path, map[string]bool{}, &x))
		return
	}
	var x modelo.Correo
	v.result(v.Cliente.Solicitud("GET", path, nil, &x))
	fmt.Printf("De: %s\nAsunto: %s\nFecha: %s\nContenido: %s\n", x.Remitente, x.Asunto, x.Fecha, x.Contenido)
}
func (v *VistaBandeja) admin() {
	fmt.Println("1 Listar usuarios 2 Registrar 3 Modificar 4 Desactivar")
	op := v.leer("Opción: ")
	var in map[string]any
	path := "/usuarios"
	method := "GET"
	switch op {
	case "1":
	case "2":
		method = "POST"
		in = map[string]any{"email": v.leer("Email: "), "nombre": v.leer("Nombre: "), "password": v.leer("Contraseña temporal: "), "rol": v.leer("Rol empleado/admin: ")}
	case "3":
		method = "PATCH"
		path += "/" + v.leer("ID: ")
		in = map[string]any{"nombre": v.leer("Nuevo nombre: "), "rol": v.leer("Rol: ")}
	case "4":
		method = "DELETE"
		path += "/" + v.leer("ID: ")
	default:
		return
	}
	var out any
	v.result(v.Cliente.Solicitud(method, path, in, &out))
	fmt.Printf("%+v\n", out)
}
