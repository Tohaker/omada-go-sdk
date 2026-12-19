# ControllerPort

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AutoRefresh** | Pointer to **bool** | Auto refresh status | [optional] 
**HostName** | Pointer to **string** | Host name | [optional] 
**ManageHttpPort** | Pointer to **int32** | Controller HTTP Port should be 80 or between 1024 and 65535 | [optional] 
**ManageHttpsPort** | Pointer to **int32** | Controller HTTPS Port should be 443 or between 1024 and 65535 | [optional] 

## Methods

### NewControllerPort

`func NewControllerPort() *ControllerPort`

NewControllerPort instantiates a new ControllerPort object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewControllerPortWithDefaults

`func NewControllerPortWithDefaults() *ControllerPort`

NewControllerPortWithDefaults instantiates a new ControllerPort object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutoRefresh

`func (o *ControllerPort) GetAutoRefresh() bool`

GetAutoRefresh returns the AutoRefresh field if non-nil, zero value otherwise.

### GetAutoRefreshOk

`func (o *ControllerPort) GetAutoRefreshOk() (*bool, bool)`

GetAutoRefreshOk returns a tuple with the AutoRefresh field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoRefresh

`func (o *ControllerPort) SetAutoRefresh(v bool)`

SetAutoRefresh sets AutoRefresh field to given value.

### HasAutoRefresh

`func (o *ControllerPort) HasAutoRefresh() bool`

HasAutoRefresh returns a boolean if a field has been set.

### GetHostName

`func (o *ControllerPort) GetHostName() string`

GetHostName returns the HostName field if non-nil, zero value otherwise.

### GetHostNameOk

`func (o *ControllerPort) GetHostNameOk() (*string, bool)`

GetHostNameOk returns a tuple with the HostName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostName

`func (o *ControllerPort) SetHostName(v string)`

SetHostName sets HostName field to given value.

### HasHostName

`func (o *ControllerPort) HasHostName() bool`

HasHostName returns a boolean if a field has been set.

### GetManageHttpPort

`func (o *ControllerPort) GetManageHttpPort() int32`

GetManageHttpPort returns the ManageHttpPort field if non-nil, zero value otherwise.

### GetManageHttpPortOk

`func (o *ControllerPort) GetManageHttpPortOk() (*int32, bool)`

GetManageHttpPortOk returns a tuple with the ManageHttpPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetManageHttpPort

`func (o *ControllerPort) SetManageHttpPort(v int32)`

SetManageHttpPort sets ManageHttpPort field to given value.

### HasManageHttpPort

`func (o *ControllerPort) HasManageHttpPort() bool`

HasManageHttpPort returns a boolean if a field has been set.

### GetManageHttpsPort

`func (o *ControllerPort) GetManageHttpsPort() int32`

GetManageHttpsPort returns the ManageHttpsPort field if non-nil, zero value otherwise.

### GetManageHttpsPortOk

`func (o *ControllerPort) GetManageHttpsPortOk() (*int32, bool)`

GetManageHttpsPortOk returns a tuple with the ManageHttpsPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetManageHttpsPort

`func (o *ControllerPort) SetManageHttpsPort(v int32)`

SetManageHttpsPort sets ManageHttpsPort field to given value.

### HasManageHttpsPort

`func (o *ControllerPort) HasManageHttpsPort() bool`

HasManageHttpsPort returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


