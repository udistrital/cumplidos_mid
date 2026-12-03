package helpers

import (
	"time"

	"github.com/astaxie/beego"
	"github.com/udistrital/cumplidos_mid/models"
)

func ValidarPeriodoCargaCumplido(dependencia_supervisor string, anio string, mes string) (Validacion models.ValidacionFechaCargaCumplido, outputError map[string]interface{}) {
	defer func() {
		if err := recover(); err != nil {
			outputError = map[string]interface{}{"funcion": "/ValidarPeriodoCargaCumplido", "err": err, "status": "502"}
			panic(outputError)
		}
	}()

	var respuesta_peticion map[string]interface{}
	var fechasCargaCumplido []models.FechasCargaCumplidos
	query := "?query=Dependencia:" + dependencia_supervisor + ",Mes.in:" + mes + "|0,Anio.in:" + anio + "|0"
	order := "&order=desc"
	sortby := "&sortby=FechaModificacion"
	limit := "&limit=0"
	if response, err := GetJsonTest(beego.AppConfig.String("UrlCrudCumplidos")+"/fechas_carga_cumplidos/"+query+sortby+order+limit, &respuesta_peticion); (err == nil) && (response == 200) {
		// NOTA: contraparte del comportamiento del ORM del CRUD.
		// El ORM etiqueta el reloj de pared del disco con la hora local (-05:00),
		// de modo que el instante absoluto que emite corresponde a la hora real.
		// time.Now() devuelve la hora local del servidor (UTC-5); restar 5 h la
		// convierte al mismo instante universal que usa el CRUD, haciendo la
		// comparación válida.
		// ELIMINAR a la vez que corregirDesfaseCRUD() del MF cuando el CRUD corrija
		// su zona: RegisterDataBase(..., "...?timezone=America%2FBogota") o
		// ALTER DATABASE ... SET timezone = 'America/Bogota'.
		fecha_actual := time.Now().Add(-time.Hour * 5)
		Validacion.FechaActual = fecha_actual
		if len(respuesta_peticion["Data"].([]interface{})[0].(map[string]interface{})) != 0 {

			LimpiezaRespuestaRefactor(respuesta_peticion, &fechasCargaCumplido)
			fechas_periodo_parametrizado := fechasCargaCumplido[0]
			if fechas_periodo_parametrizado.FechaInicio.Year() == 1 && fechas_periodo_parametrizado.FechaFin.Year() == 1 { //Sin periodo parametrizado
				Validacion.CargaHabilitada = true
			} else { //Periodo parametrizado
				// NOTA: DECISIÓN — no truncar FechaInicio/FechaFin a día completo.
				// La versión original (Violeth) truncaba para replicar el legacy AngularJS,
				// que nunca usó la hora almacenada (setHours reemplazaba el campo y descartaba
				// la hora guardada). Esta versión conserva la hora exacta del usuario para
				// habilitar granularidad fina de hora. Ver detalle en CLAUDE.md §Tarea 6.
				Validacion.Periodo.Inicio = fechas_periodo_parametrizado.FechaInicio
				Validacion.Periodo.Fin = fechas_periodo_parametrizado.FechaFin
				if fecha_actual.Before(fechas_periodo_parametrizado.FechaFin) && fecha_actual.After(fechas_periodo_parametrizado.FechaInicio) { //dentro del periodo patrametrizado
					Validacion.CargaHabilitada = true
				} else { //fuera del periodo parametrizado
					Validacion.CargaHabilitada = false
				}
			}

		} else { //no hay ninguna parametrizacion para la carga
			Validacion.CargaHabilitada = true
		}
	}

	return
}
