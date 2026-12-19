# BatchMoveToSiteRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceMacs** | Pointer to **map[string][]string** | Device MAC addresses to be moved, grouped by device type. The map key is the device type: ap, olt, switch, or gateway. The map value is the list of device MAC addresses of that type, for example AA-BB-CC-DD-EE-FF. Omit a device type (or pass an empty list) when no device of that type is moved. Example: {\&quot;switch\&quot;: [\&quot;AA-BB-CC-DD-EE-FF\&quot;], \&quot;ap\&quot;: [\&quot;11-22-33-44-55-66\&quot;]}. | [optional] 
**TargetSite** | **string** | ID of the target site (siteId) to which the devices are moved. | 

## Methods

### NewBatchMoveToSiteRequest

`func NewBatchMoveToSiteRequest(targetSite string, ) *BatchMoveToSiteRequest`

NewBatchMoveToSiteRequest instantiates a new BatchMoveToSiteRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBatchMoveToSiteRequestWithDefaults

`func NewBatchMoveToSiteRequestWithDefaults() *BatchMoveToSiteRequest`

NewBatchMoveToSiteRequestWithDefaults instantiates a new BatchMoveToSiteRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceMacs

`func (o *BatchMoveToSiteRequest) GetDeviceMacs() map[string][]string`

GetDeviceMacs returns the DeviceMacs field if non-nil, zero value otherwise.

### GetDeviceMacsOk

`func (o *BatchMoveToSiteRequest) GetDeviceMacsOk() (*map[string][]string, bool)`

GetDeviceMacsOk returns a tuple with the DeviceMacs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceMacs

`func (o *BatchMoveToSiteRequest) SetDeviceMacs(v map[string][]string)`

SetDeviceMacs sets DeviceMacs field to given value.

### HasDeviceMacs

`func (o *BatchMoveToSiteRequest) HasDeviceMacs() bool`

HasDeviceMacs returns a boolean if a field has been set.

### GetTargetSite

`func (o *BatchMoveToSiteRequest) GetTargetSite() string`

GetTargetSite returns the TargetSite field if non-nil, zero value otherwise.

### GetTargetSiteOk

`func (o *BatchMoveToSiteRequest) GetTargetSiteOk() (*string, bool)`

GetTargetSiteOk returns a tuple with the TargetSite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetSite

`func (o *BatchMoveToSiteRequest) SetTargetSite(v string)`

SetTargetSite sets TargetSite field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


