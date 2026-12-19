# LanPortMappingOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DstPort** | Pointer to **string** | destination port id | [optional] 
**SrcPorts** | Pointer to **[]string** | source port ids | [optional] 

## Methods

### NewLanPortMappingOpenApiVO

`func NewLanPortMappingOpenApiVO() *LanPortMappingOpenApiVO`

NewLanPortMappingOpenApiVO instantiates a new LanPortMappingOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLanPortMappingOpenApiVOWithDefaults

`func NewLanPortMappingOpenApiVOWithDefaults() *LanPortMappingOpenApiVO`

NewLanPortMappingOpenApiVOWithDefaults instantiates a new LanPortMappingOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDstPort

`func (o *LanPortMappingOpenApiVO) GetDstPort() string`

GetDstPort returns the DstPort field if non-nil, zero value otherwise.

### GetDstPortOk

`func (o *LanPortMappingOpenApiVO) GetDstPortOk() (*string, bool)`

GetDstPortOk returns a tuple with the DstPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDstPort

`func (o *LanPortMappingOpenApiVO) SetDstPort(v string)`

SetDstPort sets DstPort field to given value.

### HasDstPort

`func (o *LanPortMappingOpenApiVO) HasDstPort() bool`

HasDstPort returns a boolean if a field has been set.

### GetSrcPorts

`func (o *LanPortMappingOpenApiVO) GetSrcPorts() []string`

GetSrcPorts returns the SrcPorts field if non-nil, zero value otherwise.

### GetSrcPortsOk

`func (o *LanPortMappingOpenApiVO) GetSrcPortsOk() (*[]string, bool)`

GetSrcPortsOk returns a tuple with the SrcPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSrcPorts

`func (o *LanPortMappingOpenApiVO) SetSrcPorts(v []string)`

SetSrcPorts sets SrcPorts field to given value.

### HasSrcPorts

`func (o *LanPortMappingOpenApiVO) HasSrcPorts() bool`

HasSrcPorts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


