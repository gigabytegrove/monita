package api

import (
	"errors"
	"io"
	"net/http"

	"github.com/gigabytegrove/monita/auth"
	"github.com/gigabytegrove/monita/model"
	"github.com/gigabytegrove/monita/plugin/compat"
	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

const maxPluginPanelBytes = 256 << 10

// pluginPanel is the settings page of a built-in plugin.
type pluginPanel struct {
	compat.Panel
	Values map[string]any `json:"values"`
	Status compat.Status  `json:"status"`
}

func (c *PluginAPI) isAdmin(userID uint) bool {
	user, err := c.DB.GetUserByID(userID)
	return err == nil && user != nil && user.Admin
}

// builtIn finds the built-in plugin of the signed-in user, or answers with an error.
func (c *PluginAPI) builtIn(ctx *gin.Context, id uint) (*model.PluginConf, compat.BuiltInInstance, bool) {
	conf, err := c.DB.GetPluginConfByID(id)
	if !successOrAbort(ctx, 500, err) {
		return nil, nil, false
	}
	if conf == nil || !isPluginOwner(ctx, conf) {
		ctx.AbortWithError(404, errors.New("unknown plugin"))
		return nil, nil, false
	}
	instance, err := c.Manager.Instance(id)
	if err != nil {
		ctx.AbortWithError(404, errors.New("plugin instance not found"))
		return nil, nil, false
	}
	live, ok := instance.(compat.BuiltInInstance)
	if !ok {
		ctx.AbortWithError(400, errors.New("this plugin has no settings page"))
		return nil, nil, false
	}
	if p, found := c.Manager.BuiltIn(conf.ModulePath); found && p.AdminOnly() && !c.isAdmin(auth.GetUserID(ctx)) {
		ctx.AbortWithError(403, errors.New("only administrators can use this plugin"))
		return nil, nil, false
	}
	return conf, live, true
}

func writePanel(ctx *gin.Context, conf *model.PluginConf, instance compat.BuiltInInstance) {
	config := instance.DefaultConfig()
	if err := yaml.Unmarshal(conf.Config, config); err != nil {
		config = instance.DefaultConfig()
	}
	raw, err := yaml.Marshal(config)
	values := map[string]any{}
	if err == nil {
		err = yaml.Unmarshal(raw, &values)
	}
	if !successOrAbort(ctx, 500, err) {
		return
	}
	ctx.JSON(http.StatusOK, pluginPanel{Panel: instance.Panel(), Values: values, Status: instance.Status()})
}

// GetPanel returns the settings form and status of a built-in plugin.
// swagger:operation GET /plugin/{id}/panel plugin getPluginPanel
//
// Get the settings and status of a built-in plugin.
//
//	---
//	consumes: [application/json]
//	produces: [application/json]
//	parameters:
//	- name: id
//	  in: path
//	  description: the plugin id
//	  required: true
//	  type: integer
//	  format: int64
//	security: [clientTokenAuthorizationHeader: [], clientTokenHeader: [], clientTokenQuery: [], basicAuth: []]
//	responses:
//	  200:
//	    description: Ok
//	    schema:
//	      type: object
//	  400:
//	    description: Bad Request
//	    schema:
//	        $ref: "#/definitions/Error"
//	  401:
//	    description: Unauthorized
//	    schema:
//	        $ref: "#/definitions/Error"
//	  403:
//	    description: Forbidden
//	    schema:
//	        $ref: "#/definitions/Error"
//	  404:
//	    description: Not Found
//	    schema:
//	        $ref: "#/definitions/Error"
func (c *PluginAPI) GetPanel(ctx *gin.Context) {
	withID(ctx, "id", func(id uint) {
		if conf, instance, ok := c.builtIn(ctx, id); ok {
			writePanel(ctx, conf, instance)
		}
	})
}

// UpdatePanel saves the settings of a built-in plugin.
// swagger:operation PUT /plugin/{id}/panel plugin updatePluginPanel
//
// Save the settings of a built-in plugin.
//
//	---
//	consumes: [application/json]
//	produces: [application/json]
//	parameters:
//	- name: id
//	  in: path
//	  description: the plugin id
//	  required: true
//	  type: integer
//	  format: int64
//	- name: body
//	  in: body
//	  description: the settings, by key
//	  required: true
//	  schema:
//	    type: object
//	security: [clientTokenAuthorizationHeader: [], clientTokenHeader: [], clientTokenQuery: [], basicAuth: []]
//	responses:
//	  200:
//	    description: Ok
//	    schema:
//	      type: object
//	  400:
//	    description: Bad Request
//	    schema:
//	        $ref: "#/definitions/Error"
//	  401:
//	    description: Unauthorized
//	    schema:
//	        $ref: "#/definitions/Error"
//	  403:
//	    description: Forbidden
//	    schema:
//	        $ref: "#/definitions/Error"
//	  404:
//	    description: Not Found
//	    schema:
//	        $ref: "#/definitions/Error"
func (c *PluginAPI) UpdatePanel(ctx *gin.Context) {
	withID(ctx, "id", func(id uint) {
		conf, instance, ok := c.builtIn(ctx, id)
		if !ok {
			return
		}
		body, err := io.ReadAll(io.LimitReader(ctx.Request.Body, maxPluginPanelBytes+1))
		if !successOrAbort(ctx, 400, err) {
			return
		}
		if len(body) > maxPluginPanelBytes {
			ctx.AbortWithError(http.StatusRequestEntityTooLarge, errors.New("the settings are too large"))
			return
		}
		// JSON is valid YAML, so the settings go through the same names as the YAML config.
		config := instance.DefaultConfig()
		if err := yaml.Unmarshal(body, config); err != nil {
			ctx.AbortWithError(400, errors.New("a setting has the wrong form"))
			return
		}
		if err := instance.ValidateAndSetConfig(config); err != nil {
			ctx.AbortWithError(400, err)
			return
		}
		raw, err := yaml.Marshal(config)
		if !successOrAbort(ctx, 500, err) {
			return
		}
		conf.Config = raw
		if !successOrAbort(ctx, 500, c.DB.UpdatePluginConfig(conf.ID, raw)) {
			return
		}
		writePanel(ctx, conf, instance)
	})
}

// CheckNow makes a built-in plugin check right away.
// swagger:operation POST /plugin/{id}/check plugin checkPlugin
//
// Make a built-in plugin check right away.
//
//	---
//	produces: [application/json]
//	parameters:
//	- name: id
//	  in: path
//	  description: the plugin id
//	  required: true
//	  type: integer
//	  format: int64
//	security: [clientTokenAuthorizationHeader: [], clientTokenHeader: [], clientTokenQuery: [], basicAuth: []]
//	responses:
//	  202:
//	    description: Accepted
//	  400:
//	    description: Bad Request
//	    schema:
//	        $ref: "#/definitions/Error"
//	  401:
//	    description: Unauthorized
//	    schema:
//	        $ref: "#/definitions/Error"
//	  403:
//	    description: Forbidden
//	    schema:
//	        $ref: "#/definitions/Error"
//	  404:
//	    description: Not Found
//	    schema:
//	        $ref: "#/definitions/Error"
func (c *PluginAPI) CheckNow(ctx *gin.Context) {
	withID(ctx, "id", func(id uint) {
		if _, instance, ok := c.builtIn(ctx, id); ok {
			if err := instance.CheckNow(); err != nil {
				ctx.AbortWithError(400, err)
				return
			}
			ctx.Status(http.StatusAccepted)
		}
	})
}
