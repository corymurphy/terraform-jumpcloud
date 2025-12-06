package main

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceCommand() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceCommandCreate,
		ReadContext:   resourceCommandRead,
		UpdateContext: resourceCommandUpdate,
		DeleteContext: resourceCommandDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The name of the command",
			},
			"command": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The command to execute",
			},
			"command_type": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Type of command (windows, linux, mac)",
			},
			"user": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "User to run the command as",
			},
			"sudo": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Run command with sudo",
			},
			"shell": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Shell to use for execution",
			},
			"timeout": {
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "120",
				Description: "Command timeout in seconds",
			},
			"launch_type": {
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "manual",
				Description: "Launch type (manual, trigger, scheduled)",
			},
			"schedule": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Cron schedule for scheduled commands",
			},
			"schedule_repeat_type": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Schedule repeat type",
			},
			"trigger": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Trigger condition",
			},
			"files": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Files associated with the command",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"organization": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Organization ID",
			},
		},
	}
}

func resourceCommandCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*providerConfig)
	client := config.Client

	cmd := &Command{
		Name:               d.Get("name").(string),
		Command:            d.Get("command").(string),
		CommandType:        d.Get("command_type").(string),
		User:               d.Get("user").(string),
		Sudo:               d.Get("sudo").(bool),
		Shell:              d.Get("shell").(string),
		Timeout:            d.Get("timeout").(string),
		LaunchType:         d.Get("launch_type").(string),
		Schedule:           d.Get("schedule").(string),
		ScheduleRepeatType: d.Get("schedule_repeat_type").(string),
		Trigger:            d.Get("trigger").(string),
	}

	if v, ok := d.GetOk("files"); ok {
		files := v.([]interface{})
		cmd.Files = make([]string, len(files))
		for i, f := range files {
			cmd.Files[i] = f.(string)
		}
	}

	created, err := client.CreateCommand(cmd)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(created.ID)

	return resourceCommandRead(ctx, d, meta)
}

func resourceCommandRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*providerConfig)
	client := config.Client

	var diags diag.Diagnostics

	cmd, err := client.GetCommand(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	d.Set("name", cmd.Name)
	d.Set("command", cmd.Command)
	d.Set("command_type", cmd.CommandType)
	d.Set("user", cmd.User)
	d.Set("sudo", cmd.Sudo)
	d.Set("shell", cmd.Shell)
	d.Set("timeout", cmd.Timeout)
	d.Set("launch_type", cmd.LaunchType)
	d.Set("schedule", cmd.Schedule)
	d.Set("schedule_repeat_type", cmd.ScheduleRepeatType)
	d.Set("trigger", cmd.Trigger)
	d.Set("organization", cmd.Organization)
	d.Set("files", cmd.Files)

	return diags
}

func resourceCommandUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*providerConfig)
	client := config.Client

	cmd := &Command{
		Name:               d.Get("name").(string),
		Command:            d.Get("command").(string),
		CommandType:        d.Get("command_type").(string),
		User:               d.Get("user").(string),
		Sudo:               d.Get("sudo").(bool),
		Shell:              d.Get("shell").(string),
		Timeout:            d.Get("timeout").(string),
		LaunchType:         d.Get("launch_type").(string),
		Schedule:           d.Get("schedule").(string),
		ScheduleRepeatType: d.Get("schedule_repeat_type").(string),
		Trigger:            d.Get("trigger").(string),
	}

	if v, ok := d.GetOk("files"); ok {
		files := v.([]interface{})
		cmd.Files = make([]string, len(files))
		for i, f := range files {
			cmd.Files[i] = f.(string)
		}
	}

	_, err := client.UpdateCommand(d.Id(), cmd)
	if err != nil {
		return diag.FromErr(err)
	}

	return resourceCommandRead(ctx, d, meta)
}

func resourceCommandDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*providerConfig)
	client := config.Client

	var diags diag.Diagnostics

	err := client.DeleteCommand(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId("")

	return diags
}
