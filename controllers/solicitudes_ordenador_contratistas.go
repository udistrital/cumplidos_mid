package controllers

import (
	"encoding/json"
	_ "encoding/json"
	"fmt"
	"strconv"
	_ "time"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/logs"
	_ "github.com/astaxie/beego/logs"
	"github.com/udistrital/cumplidos_mid/helpers"
	_ "github.com/udistrital/cumplidos_mid/helpers"
	"github.com/udistrital/cumplidos_mid/models"
	"github.com/udistrital/cumplidos_mid/services"
)

// SolicitudesOrdenadorContratistasController operations for SolicitudesOrdenadorContratistas
type SolicitudesOrdenadorContratistasController struct {
	beego.Controller
	certificacionService services.ICertificacionService
}

// SetCertificacionService inyección de dependencia
func (c *SolicitudesOrdenadorContratistasController) SetCertificacionService(service services.ICertificacionService) {
	c.certificacionService = service
}

// URLMapping ...
func (c *SolicitudesOrdenadorContratistasController) URLMapping() {
	c.Mapping("GetSolicitudesOrdenadorContratistas", c.GetSolicitudesOrdenadorContratistas)
	c.Mapping("AprobarMultiplesPagosContratistas", c.AprobarMultiplesPagosContratistas)
	c.Mapping("CertificacionCumplidosContratistas", c.CertificacionCumplidosContratistas)
	c.Mapping("GetInfoOrdanador", c.GetInfoOrdanador)
	c.Mapping("GetCumplidosRevertiblesPorOrdenador", c.GetCumplidosRevertiblesPorOrdenador)
	c.Mapping("GetDependenciasOrdenador", c.GetDependenciasOrdenador)
}

// SolicitudesOrdenadorContratistasController ...
// @Title GetSolicitudesOrdenadorContratistas
// @Description create GetSolicitudesOrdenadorContratistas
// @Param docordenador path string true "Número del documento del supervisor"
// @Param	limit	query	string	false	"Limit the size of result set. Must be an integer"
// @Param	offset	query	string	false	"Start position of result set. Must be an integer"
// @Success 200 {object} []models.PagoContratistaCdpRp
// @Failure 404 not found resource
// @router /solicitudes/:docordenador [get]
func (c *SolicitudesOrdenadorContratistasController) GetSolicitudesOrdenadorContratistas() {

	limit, _ := c.GetInt("limit")
	offset, _ := c.GetInt("offset")

	//defer helpers.GestionError(c)
	defer func() {
		if err := recover(); err != nil {
			logs.Error(err)
			localError := err.(map[string]interface{})
			c.Data["mesaage"] = (beego.AppConfig.String("appname") + "/" + "SolicitudesOrdenadorContratistasController" + "/" + (localError["funcion"]).(string))
			c.Data["data"] = (localError["err"])
			if status, ok := localError["status"]; ok {
				c.Abort(status.(string))
			} else {
				c.Abort("404")
			}
		}
	}()

	if len(c.GetString(":docordenador")) < 3 {
		panic(map[string]interface{}{"funcion": "GetSolicitudesOrdenadorContratistas", "err": "Error en los parametros de ingreso", "status": "400"})
	}

	if pagos_contratista_cdp_rp, err := helpers.SolicitudesOrdenadorContratistas(c.GetString(":docordenador"), limit, offset); err != nil {
		panic(err)

	} else {
		c.Ctx.Output.SetStatus(200)
		c.Data["json"] = map[string]interface{}{"Success": true, "Status": "200", "Message": "Successful", "Data": pagos_contratista_cdp_rp}
	}

	c.ServeJSON()

}

// SolicitudesOrdenadorContratistasController ...
// @Title AprobarMultiplesPagosContratistas
// @Description create AprobarMultiplesPagosContratistas
// @Param	body		body 	[]models.PagoContratistaCdpRp	true		"body for SoportePagoMensual content"
// @Success 201			Ok
// @Failure 400 the request contains incorrect syntax
// @router /aprobar_pagos [post]
func (c *SolicitudesOrdenadorContratistasController) AprobarMultiplesPagosContratistas() {
	//defer helpers.GestionError(c)
	defer func() {
		if err := recover(); err != nil {
			logs.Error(err)
			localError := err.(map[string]interface{})
			c.Data["mesaage"] = (beego.AppConfig.String("appname") + "/" + "SolicitudesOrdenadorContratistasController" + "/" + (localError["funcion"]).(string))
			c.Data["data"] = (localError["err"])
			if status, ok := localError["status"]; ok {
				c.Abort(status.(string))
			} else {
				c.Abort("404")
			}
		}
	}()

	var v []models.PagoContratistaCdpRp
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err == nil {
		if err := helpers.AprobacionPagosContratistas(v); err == nil {
			//c.Data["json"] = "OK"
			c.Ctx.Output.SetStatus(201)
			c.Data["json"] = map[string]interface{}{"Success": true, "Status": "201", "Message": "Successful", "Data": "OK"}
		} else {
			panic(err)
		}
	} else {
		panic(map[string]interface{}{"funcion": "AprobarMultiplesPagosContratistas", "err": err.Error(), "status": "400"})
	}

	c.ServeJSON()
}

// CertificacionCumplidosContratistas obtiene certificaciones de cumplidos para un periodo
// filtrando aprobaciones desde fechaInicio.
// @Title certificacion_cumplidos_contratistas
// @Description get certificacion_cumplidos_contratistas
// @Param fechaInicio query string true "Fecha inicio de aprobación en formato YYYY-MM-DD"
// @Param dependencia query string true "Código de la dependencia"
// @Param mes query string false "Mes del periodo del cumplido en formato MM"
// @Param anio query string false "Año del periodo del cumplido en formato YYYY"
// @Success 200 {object} []models.Persona
// @Failure 404 not found resource
// @router /certificaciones [get]
func (c *SolicitudesOrdenadorContratistasController) CertificacionCumplidosContratistas() {
	fechaInicio := c.GetString("fechaInicio")
	dependencia := c.GetString("dependencia")
	mes := c.GetString("mes")
	anio := c.GetString("anio")

	// Inicializar service si no está
	if c.certificacionService == nil {
		c.certificacionService = services.NewCertificacionService()
	}

	defer func() {
		if err := recover(); err != nil {
			logs.Error("Panic in CertificacionCumplidosContratistas: %v", err)
			var localError map[string]interface{}
			if e, ok := err.(map[string]interface{}); ok {
				localError = e
			} else {
				localError = map[string]interface{}{"funcion": "CertificacionCumplidosContratistas", "err": fmt.Sprintf("%v", err), "status": "500"}
			}
			c.Data["mesaage"] = (beego.AppConfig.String("appname") + "/" + "SolicitudesOrdenadorContratistasController" + "/" + "CertificacionCumplidosContratistas")
			c.Data["data"] = localError["err"]
			if status, ok := localError["status"]; ok {
				c.Abort(status.(string))
			} else {
				c.Abort("500")
			}
		}
	}()

	// Validación de parametro
	if fechaInicio == "" || dependencia == "" {
		panic(map[string]interface{}{"funcion": "CertificacionCumplidosContratistas", "err": "Fecha inicio y dependencia requeridas", "status": "400"})
	}

	personas, err := c.certificacionService.GetCertificaciones(fechaInicio, dependencia, mes, anio)
	if err != nil {
		panic(err)
	}

	c.Ctx.Output.SetStatus(200)
	c.Data["json"] = map[string]interface{}{"Success": true, "Status": "200", "Message": "Successful", "Data": personas}
	c.ServeJSON()
}

// SolicitudesOrdenadorContratistasController ...
// @Title GetSolicitudesOrdenadorContratistasDependencia
// @Description create GetSolicitudesOrdenadorContratistasDependencia
// @Param docordenador path string true "Número del documento del supervisor"
// @Param cod_dependencia path string true "cod_dependencia"
// @Param	limit	query	string	false	"Limit the size of result set. Must be an integer"
// @Param	offset	query	string	false	"Start position of result set. Must be an integer"
// @Success 200 {object} []models.PagoContratistaCdpRp
// @Failure 404 not found resource
// @router /solicitudes_dependencia/:docordenador/:cod_dependencia [get]
func (c *SolicitudesOrdenadorContratistasController) GetSolicitudesOrdenadorContratistasDependencia() {

	doc_ordenador := c.GetString(":docordenador")
	cod_dependencia := c.GetString(":cod_dependencia")
	limit, _ := c.GetInt("limit")
	offset, _ := c.GetInt("offset")

	//función que maneja el error
	defer func() {
		if err := recover(); err != nil {
			logs.Error(err)
			localError := err.(map[string]interface{})
			c.Data["mesaage"] = (beego.AppConfig.String("appname") + "/" + "SolicitudesOrdenadorContratistasController" + "/" + (localError["funcion"]).(string))
			c.Data["data"] = (localError["err"])
			if status, ok := localError["status"]; ok {
				c.Abort(status.(string))
			} else {
				c.Abort("404")
			}
		}
	}()
	//Validación de parametros de entrada

	if len(doc_ordenador) < 2 {
		panic(map[string]interface{}{"funcion": "GetSolicitudesOrdenadorContratistasDependencia", "err": "Error en los parametros de ingreso", "status": "400"})
	}

	if pagos_contratista_cdp_rp, err := helpers.ContratosContratistaDependencia(doc_ordenador, cod_dependencia, limit, offset); err != nil || len(pagos_contratista_cdp_rp) == 0 {
		if err == nil {
			panic(map[string]interface{}{"funcion": "GetSolicitudesOrdenadorContratistasDependencia", "err": "No se encontraron registros"})
		} else {
			panic(err)
		}
	} else {
		c.Ctx.Output.SetStatus(200)
		c.Data["json"] = map[string]interface{}{"Success": true, "Status": "200", "Message": "Successful", "Data": pagos_contratista_cdp_rp}
	}
	c.ServeJSON()

}

// SolicitudesOrdenadorContratistasController ...
// @Title GetInfoOrdanador
// @Description ObtenerInfoOrdenador trae la informacion de un ordenador del gasto a partir de su numero de contrato y ano de vigencia
// @Param numero_contrato path string true "Numero de contrato en la tabla contrato general"
// @Param vigencia path int true "Vigencia del contrato en la tabla contrato general"
// @Success 200 {object} models.InformacionOrdenador
// @Failure 404 not found resource
// @router /informacion_ordenador/:numero_contrato/:vigencia [get]
func (c *SolicitudesOrdenadorContratistasController) GetInfoOrdanador() {

	numero_contrato := c.GetString(":numero_contrato")
	vigencia := c.GetString(":vigencia")

	defer func() {
		if err := recover(); err != nil {
			logs.Error(err)
			localError := err.(map[string]interface{})
			c.Data["mesaage"] = (beego.AppConfig.String("appname") + "/" + "SolicitudesOrdenadorController" + (localError["funcion"]).(string))
			c.Data["data"] = (localError["err"])
			if status, ok := localError["status"]; ok {
				c.Abort(status.(string))
			} else {
				c.Abort("404")
			}
		}
	}()

	_, err1 := strconv.Atoi(vigencia)

	if (err1 != nil) || (len(vigencia) != 4) {
		panic(map[string]interface{}{"funcion": "ObtenerDependenciaOrdenador", "err": "Error en los parametros de ingreso", "status": "400"})
	}

	if informacion_ordenador, err := helpers.TraerInfoOrdenador(numero_contrato, vigencia); err == nil {
		c.Ctx.Output.SetStatus(200)
		c.Data["json"] = map[string]interface{}{"Success": true, "Status": "200", "Message": "Successful", "Data": informacion_ordenador}
	} else {
		panic(err)
	}
	c.ServeJSON()
}

// SolicitudesOrdenadorContratistasController ...
// @Title GetCumplidosRevertiblesPorOrdenador
// @Description create GetCumplidosRevertiblesPorOrdenador
// @Param docordenador path string true "Número del documento del ordenador"
// @Success 200 {object} []models.PagoContratistaCdpRp
// @Failure 404 not found resource
// @router /cumplidos_revertibles/:docordenador [get]
func (c *SolicitudesOrdenadorContratistasController) GetCumplidosRevertiblesPorOrdenador() {

	//defer helpers.GestionError(c)
	defer func() {
		if err := recover(); err != nil {
			logs.Error(err)
			localError := err.(map[string]interface{})
			c.Data["mesaage"] = (beego.AppConfig.String("appname") + "/" + "SolicitudesOrdenadorContratistasController" + "/" + (localError["funcion"]).(string))
			c.Data["data"] = (localError["err"])
			if status, ok := localError["status"]; ok {
				c.Abort(status.(string))
			} else {
				c.Abort("404")
			}
		}
	}()

	if len(c.GetString(":docordenador")) < 3 {
		panic(map[string]interface{}{"funcion": "GetCumplidosRevertiblesPorOrdenador", "err": "Error en los parametros de ingreso", "status": "400"})
	}

	if cumplidos_revertibles, err := helpers.GetCumplidosRevertiblesPorOrdenador(c.GetString(":docordenador")); err != nil {
		panic(err)

	} else {
		c.Ctx.Output.SetStatus(200)
		c.Data["json"] = map[string]interface{}{"Success": true, "Status": "200", "Message": "Successful", "Data": cumplidos_revertibles}
	}

	c.ServeJSON()

}

// SolicitudesOrdenadorContratistasController ...
// @Title GetDependenciasOrdenador
// @Description get SIC dependencies for an ordering officer by document number
// @Param docordenador path string true "Número del documento del ordenador del gasto"
// @Success 200 {object} []models.DependenciaSimple
// @Failure 404 not found resource
// @router /dependencias/:docordenador [get]
func (c *SolicitudesOrdenadorContratistasController) GetDependenciasOrdenador() {

	doc_ordenador := c.GetString(":docordenador")

	defer func() {
		if err := recover(); err != nil {
			logs.Error(err)
			localError := err.(map[string]interface{})
			c.Data["mesaage"] = (beego.AppConfig.String("appname") + "/" + "SolicitudesOrdenadorContratistasController" + "/" + (localError["funcion"]).(string))
			c.Data["data"] = (localError["err"])
			if status, ok := localError["status"]; ok {
				c.Abort(status.(string))
			} else {
				c.Abort("404")
			}
		}
	}()

	if len(doc_ordenador) < 3 {
		panic(map[string]interface{}{"funcion": "GetDependenciasOrdenador", "err": "Error en los parametros de ingreso", "status": "400"})
	}

	if dependencias, errDep := helpers.GetDependenciasOrdenador(doc_ordenador); errDep == nil {
		c.Ctx.Output.SetStatus(200)
		c.Data["json"] = map[string]interface{}{"Success": true, "Status": "200", "Message": "Successful", "Data": dependencias}
	} else {
		panic(errDep)
	}
	c.ServeJSON()

}
