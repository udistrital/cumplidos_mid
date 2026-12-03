package helpers

import (
	"github.com/astaxie/beego"
	"github.com/udistrital/cumplidos_mid/models"
)

// NOTA: DECISIÓN — endpoint separado de GetDependenciasOrdenador.
// dependencias_supervisor usa el rol de SUPERVISOR en administrativa_jbpm.
// dependencias_sic (usado por GetDependenciasOrdenador) usa el rol de ORDENADOR_DEL_GASTO.
// Son dos consultas distintas al mismo servicio externo; unificarlas causaría pérdida de semántica.
func GetDependenciasSupervisor(documento string) (dependenciasList []models.DependenciaSimple, errorOutput interface{}) {
	defer func() {

		if err := recover(); err != nil {
			errorOutput = map[string]interface{}{
				"Success": true,
				"Status":  502,
				"Message": "Error al consultar las dependencias: " + documento,
				"Error":   err,
			}
			panic(errorOutput)
		}
	}()
	var respuesta map[string]interface{}
	if response, err := getJsonWSO2Test(beego.AppConfig.String("UrlAdministrativaJBPM")+"/dependencias_supervisor/"+documento, &respuesta); (err == nil) && (response == 200) {

		if respuesta != nil {

			if dependenciasMap, ok := respuesta["dependencias"].(map[string]interface{}); ok {

				for _, depList := range dependenciasMap {

					if list, ok := depList.([]interface{}); ok {

						for _, dep := range list {

							depMap := dep.(map[string]interface{})
							dependencia := models.DependenciaSimple{

								Codigo: depMap["codigo"].(string),
								Nombre: depMap["nombre"].(string),
							}
							dependenciasList = append(dependenciasList, dependencia)
						}

					}
				}
			}
		}
	} else {
		return nil, errorOutput
	}
	if dependenciasList != nil {
		return dependenciasList, nil
	}

	return nil, nil
}

// NOTA: DECISIÓN — endpoint separado de GetDependenciasSupervisor.
// dependencias_sic usa el rol ORDENADOR_DEL_GASTO (SIC) en administrativa_jbpm.
func GetDependenciasOrdenador(documento string) (dependenciasList []models.DependenciaSimple, errorOutput interface{}) {
	defer func() {

		if err := recover(); err != nil {
			errorOutput = map[string]interface{}{
				"Success": true,
				"Status":  502,
				"Message": "Error al consultar las dependencias: " + documento,
				"Error":   err,
			}
			panic(errorOutput)
		}
	}()
	var respuesta map[string]interface{}
	if response, err := getJsonWSO2Test(beego.AppConfig.String("UrlAdministrativaJBPM")+"/dependencias_sic/"+documento, &respuesta); (err == nil) && (response == 200) {

		if respuesta != nil {

			if dependenciasMap, ok := respuesta["DependenciasSic"].(map[string]interface{}); ok {

				for _, depList := range dependenciasMap {

					if list, ok := depList.([]interface{}); ok {

						for _, dep := range list {

							depMap := dep.(map[string]interface{})
							dependencia := models.DependenciaSimple{

								Codigo: depMap["ESFCODIGODEP"].(string),
								Nombre: depMap["ESFDEPENCARGADA"].(string),
							}
							dependenciasList = append(dependenciasList, dependencia)
						}

					}
				}
			}
		}
	} else {

		return nil, errorOutput
	}
	if dependenciasList != nil {
		return dependenciasList, nil
	}

	return nil, nil
}

func GetDependenciasRolGeneral() (dependenciasList []models.DependenciaSimple, errorOutput interface{}) {

	defer func() {

		if err := recover(); err != nil {
			errorOutput = map[string]interface{}{
				"Success": true,
				"Status":  502,
				"Message": "Error al consultar las dependencias:  para el rol general",
				"Error":   err,
			}
			panic(errorOutput)
		}
	}()
	var respuesta []interface{}
	if response, err := getJsonWSO2Test(beego.AppConfig.String("UrlcrudAgora")+"/dependencia_SIC/?limit=-1", &respuesta); (err == nil) && (response == 200) {

		dependenciasMap := make(map[string]models.DependenciaSimple)

		for _, list := range respuesta {

			depMap := list.(map[string]interface{})
			dependencia := models.DependenciaSimple{

				Codigo: depMap["ESFCODIGODEP"].(string),
				Nombre: depMap["ESFDEPENCARGADA"].(string),
			}

			dependenciasMap[dependencia.Codigo] = dependencia

		}
		for _, dependencia := range dependenciasMap {
			dependenciasList = append(dependenciasList, dependencia)
		}

	} else {

		return nil, errorOutput
	}
	if dependenciasList != nil {
		return dependenciasList, nil
	}

	return nil, nil
}
