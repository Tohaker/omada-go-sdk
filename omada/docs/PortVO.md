# PortVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConfigStack** | Pointer to **bool** | Whether the port is config stack port. | [optional] 
**Function** | Pointer to **int32** | 1:DAI, 2:IP Source Guard, 3:both DAI and IP Source Guard. | [optional] 
**IsUpDownLinkPort** | Pointer to **bool** | Whether the port is up or down link port. | [optional] 
**LagId** | Pointer to **int32** | (Wired) LAG ID. Exists only when the client is connected to the LAG | [optional] 
**MadEnable** | Pointer to **bool** | Whether the port is mad port. | [optional] 
**OswStandardPort** | Pointer to [**OswStandPortVO**](OswStandPortVO.md) | Standard Port | [optional] 
**Port** | Pointer to **int32** | The port id of the device port. | [optional] 

## Methods

### NewPortVO

`func NewPortVO() *PortVO`

NewPortVO instantiates a new PortVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPortVOWithDefaults

`func NewPortVOWithDefaults() *PortVO`

NewPortVOWithDefaults instantiates a new PortVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfigStack

`func (o *PortVO) GetConfigStack() bool`

GetConfigStack returns the ConfigStack field if non-nil, zero value otherwise.

### GetConfigStackOk

`func (o *PortVO) GetConfigStackOk() (*bool, bool)`

GetConfigStackOk returns a tuple with the ConfigStack field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfigStack

`func (o *PortVO) SetConfigStack(v bool)`

SetConfigStack sets ConfigStack field to given value.

### HasConfigStack

`func (o *PortVO) HasConfigStack() bool`

HasConfigStack returns a boolean if a field has been set.

### GetFunction

`func (o *PortVO) GetFunction() int32`

GetFunction returns the Function field if non-nil, zero value otherwise.

### GetFunctionOk

`func (o *PortVO) GetFunctionOk() (*int32, bool)`

GetFunctionOk returns a tuple with the Function field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFunction

`func (o *PortVO) SetFunction(v int32)`

SetFunction sets Function field to given value.

### HasFunction

`func (o *PortVO) HasFunction() bool`

HasFunction returns a boolean if a field has been set.

### GetIsUpDownLinkPort

`func (o *PortVO) GetIsUpDownLinkPort() bool`

GetIsUpDownLinkPort returns the IsUpDownLinkPort field if non-nil, zero value otherwise.

### GetIsUpDownLinkPortOk

`func (o *PortVO) GetIsUpDownLinkPortOk() (*bool, bool)`

GetIsUpDownLinkPortOk returns a tuple with the IsUpDownLinkPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsUpDownLinkPort

`func (o *PortVO) SetIsUpDownLinkPort(v bool)`

SetIsUpDownLinkPort sets IsUpDownLinkPort field to given value.

### HasIsUpDownLinkPort

`func (o *PortVO) HasIsUpDownLinkPort() bool`

HasIsUpDownLinkPort returns a boolean if a field has been set.

### GetLagId

`func (o *PortVO) GetLagId() int32`

GetLagId returns the LagId field if non-nil, zero value otherwise.

### GetLagIdOk

`func (o *PortVO) GetLagIdOk() (*int32, bool)`

GetLagIdOk returns a tuple with the LagId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLagId

`func (o *PortVO) SetLagId(v int32)`

SetLagId sets LagId field to given value.

### HasLagId

`func (o *PortVO) HasLagId() bool`

HasLagId returns a boolean if a field has been set.

### GetMadEnable

`func (o *PortVO) GetMadEnable() bool`

GetMadEnable returns the MadEnable field if non-nil, zero value otherwise.

### GetMadEnableOk

`func (o *PortVO) GetMadEnableOk() (*bool, bool)`

GetMadEnableOk returns a tuple with the MadEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMadEnable

`func (o *PortVO) SetMadEnable(v bool)`

SetMadEnable sets MadEnable field to given value.

### HasMadEnable

`func (o *PortVO) HasMadEnable() bool`

HasMadEnable returns a boolean if a field has been set.

### GetOswStandardPort

`func (o *PortVO) GetOswStandardPort() OswStandPortVO`

GetOswStandardPort returns the OswStandardPort field if non-nil, zero value otherwise.

### GetOswStandardPortOk

`func (o *PortVO) GetOswStandardPortOk() (*OswStandPortVO, bool)`

GetOswStandardPortOk returns a tuple with the OswStandardPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOswStandardPort

`func (o *PortVO) SetOswStandardPort(v OswStandPortVO)`

SetOswStandardPort sets OswStandardPort field to given value.

### HasOswStandardPort

`func (o *PortVO) HasOswStandardPort() bool`

HasOswStandardPort returns a boolean if a field has been set.

### GetPort

`func (o *PortVO) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *PortVO) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *PortVO) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *PortVO) HasPort() bool`

HasPort returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


