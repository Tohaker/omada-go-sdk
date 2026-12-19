# PortalPort

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AutoPortalIpEnable** | Pointer to **bool** | Auto portal IP enable status | [optional] 
**PortalHost** | Pointer to **string** | Portal Host should be a domain name or IP address | [optional] 
**PortalHttpPort** | Pointer to **int32** | Portal HTTP Port should be 80 or between 1024 and 65535 | [optional] 
**PortalHttpsPort** | Pointer to **int32** | Portal HTTPS Port should be between 1024 and 65535 | [optional] 
**PortalHttpsRedirect** | Pointer to **bool** | Portal HTTPS redirect status | [optional] 

## Methods

### NewPortalPort

`func NewPortalPort() *PortalPort`

NewPortalPort instantiates a new PortalPort object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPortalPortWithDefaults

`func NewPortalPortWithDefaults() *PortalPort`

NewPortalPortWithDefaults instantiates a new PortalPort object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutoPortalIpEnable

`func (o *PortalPort) GetAutoPortalIpEnable() bool`

GetAutoPortalIpEnable returns the AutoPortalIpEnable field if non-nil, zero value otherwise.

### GetAutoPortalIpEnableOk

`func (o *PortalPort) GetAutoPortalIpEnableOk() (*bool, bool)`

GetAutoPortalIpEnableOk returns a tuple with the AutoPortalIpEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoPortalIpEnable

`func (o *PortalPort) SetAutoPortalIpEnable(v bool)`

SetAutoPortalIpEnable sets AutoPortalIpEnable field to given value.

### HasAutoPortalIpEnable

`func (o *PortalPort) HasAutoPortalIpEnable() bool`

HasAutoPortalIpEnable returns a boolean if a field has been set.

### GetPortalHost

`func (o *PortalPort) GetPortalHost() string`

GetPortalHost returns the PortalHost field if non-nil, zero value otherwise.

### GetPortalHostOk

`func (o *PortalPort) GetPortalHostOk() (*string, bool)`

GetPortalHostOk returns a tuple with the PortalHost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortalHost

`func (o *PortalPort) SetPortalHost(v string)`

SetPortalHost sets PortalHost field to given value.

### HasPortalHost

`func (o *PortalPort) HasPortalHost() bool`

HasPortalHost returns a boolean if a field has been set.

### GetPortalHttpPort

`func (o *PortalPort) GetPortalHttpPort() int32`

GetPortalHttpPort returns the PortalHttpPort field if non-nil, zero value otherwise.

### GetPortalHttpPortOk

`func (o *PortalPort) GetPortalHttpPortOk() (*int32, bool)`

GetPortalHttpPortOk returns a tuple with the PortalHttpPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortalHttpPort

`func (o *PortalPort) SetPortalHttpPort(v int32)`

SetPortalHttpPort sets PortalHttpPort field to given value.

### HasPortalHttpPort

`func (o *PortalPort) HasPortalHttpPort() bool`

HasPortalHttpPort returns a boolean if a field has been set.

### GetPortalHttpsPort

`func (o *PortalPort) GetPortalHttpsPort() int32`

GetPortalHttpsPort returns the PortalHttpsPort field if non-nil, zero value otherwise.

### GetPortalHttpsPortOk

`func (o *PortalPort) GetPortalHttpsPortOk() (*int32, bool)`

GetPortalHttpsPortOk returns a tuple with the PortalHttpsPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortalHttpsPort

`func (o *PortalPort) SetPortalHttpsPort(v int32)`

SetPortalHttpsPort sets PortalHttpsPort field to given value.

### HasPortalHttpsPort

`func (o *PortalPort) HasPortalHttpsPort() bool`

HasPortalHttpsPort returns a boolean if a field has been set.

### GetPortalHttpsRedirect

`func (o *PortalPort) GetPortalHttpsRedirect() bool`

GetPortalHttpsRedirect returns the PortalHttpsRedirect field if non-nil, zero value otherwise.

### GetPortalHttpsRedirectOk

`func (o *PortalPort) GetPortalHttpsRedirectOk() (*bool, bool)`

GetPortalHttpsRedirectOk returns a tuple with the PortalHttpsRedirect field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortalHttpsRedirect

`func (o *PortalPort) SetPortalHttpsRedirect(v bool)`

SetPortalHttpsRedirect sets PortalHttpsRedirect field to given value.

### HasPortalHttpsRedirect

`func (o *PortalPort) HasPortalHttpsRedirect() bool`

HasPortalHttpsRedirect returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


