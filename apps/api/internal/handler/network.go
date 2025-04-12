package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/alydemah/netforge/apps/api/internal/adapter/opnsense"
	"github.com/alydemah/netforge/apps/api/internal/repository"
)

type NetworkHandler struct {
	fwRepo *repository.FirewallRepository
}

func NewNetworkHandler(fwRepo *repository.FirewallRepository) *NetworkHandler {
	return &NetworkHandler{fwRepo: fwRepo}
}

func (h *NetworkHandler) getClient(c *gin.Context) (*opnsense.Client, error) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return nil, err
	}

	fw, err := h.fwRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	return opnsense.NewClient(fw.APIURL, fw.APIKey, fw.APISecret, fw.VerifyTLS), nil
}

func (h *NetworkHandler) ListInterfaces(c *gin.Context) {
	client, err := h.getClient(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	interfaces, err := client.GetInterfaces()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, interfaces)
}

func (h *NetworkHandler) GetInterface(c *gin.Context) {
	client, err := h.getClient(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ifaceName := c.Param("iface")

	interfaces, err := client.GetInterfaces()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	for _, iface := range interfaces {
		if iface.Name == ifaceName || iface.Device == ifaceName {
			c.JSON(http.StatusOK, iface)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "interface not found"})
}

func (h *NetworkHandler) GetInterfaceTraffic(c *gin.Context) {
	client, err := h.getClient(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ifaceName := c.Param("iface")

	stats, err := client.GetInterfaceTraffic(ifaceName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *NetworkHandler) ListDHCPLeases(c *gin.Context) {
	client, err := h.getClient(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	leases, err := client.GetDHCPLeases()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, leases)
}

func (h *NetworkHandler) ListARPEntries(c *gin.Context) {
	client, err := h.getClient(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	entries, err := client.GetARPTable()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, entries)
}

func (h *NetworkHandler) ListRoutes(c *gin.Context) {
	client, err := h.getClient(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	routes, err := client.GetRoutes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, routes)
}

func (h *NetworkHandler) ListGateways(c *gin.Context) {
	client, err := h.getClient(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	gateways, err := client.GetGateways()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gateways)
}

func (h *NetworkHandler) GetSystemStatus(c *gin.Context) {
	client, err := h.getClient(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	info, err := client.GetSystemInfo()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, info)
}
